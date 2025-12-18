package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ============== 请求 / 响应结构 ==============

type TaskRequest struct {
	VehicleID string    `json:"vehicle_id"`
	RegionID  string    `json:"region_id"`
	Speeds    []float64 `json:"speeds"`   // 演示用速度序列
	CpuNeed   int       `json:"cpu_need"` // 需求 CPU 核数
	GpuNeed   int       `json:"gpu_need"` // 需求 GPU 个数
	MemNeed   int       `json:"mem_need"` // 需求内存 GB
}

type TaskResponse struct {
	TaskID       string             `json:"task_id"`
	Participants []string           `json:"participants"`
	Result       float64            `json:"result"`
	ResultHash   string             `json:"result_hash"`
	LogsDigest   string             `json:"logs_digest"`
	Scores       map[string]float64 `json:"scores,omitempty"` // 节点评分（算力+负载），便于前端展示
}

// ============== 算力镜像（来自 TB2 capacitymirror） ==============

type NodeCapacityMirror struct {
	NodeID      string `json:"node_id"`
	NodeType    string `json:"node_type"`
	RegionID    string `json:"region_id"`
	CpuCores    string `json:"cpu_cores"`
	GpuCores    string `json:"gpu_cores"`
	MemGb       string `json:"mem_gb"`
	CurrentLoad string `json:"current_load"` // 0~1
}

type NodeCapacity struct {
	CPU  int
	GPU  int
	Mem  int
	Load float64
}

type ResourceNeed struct {
	CPU int
	GPU int
	Mem int
}

func getNodeCapacityList() ([]NodeCapacityMirror, error) {
	baseURL := env("TB2_REST", "http://localhost:1317")
	url := baseURL + "/tbtwo/capacitymirror/v1/node_capacity_mirror"

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s status %s", url, resp.Status)
	}

	var out struct {
		Records []NodeCapacityMirror `json:"node_capacity_mirror"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode capacity list: %w", err)
	}
	return out.Records, nil
}

func toCapacityMap(list []NodeCapacityMirror) map[string]NodeCapacity {
	out := map[string]NodeCapacity{}
	for _, n := range list {
		cpu, _ := strconv.Atoi(n.CpuCores)
		gpu, _ := strconv.Atoi(n.GpuCores)
		mem, _ := strconv.Atoi(n.MemGb)
		load, _ := strconv.ParseFloat(n.CurrentLoad, 64) // 0~1
		out[n.NodeID] = NodeCapacity{
			CPU:  cpu,
			GPU:  gpu,
			Mem:  mem,
			Load: load,
		}
	}
	return out
}

// ============== 基于分数的可信镜像（TB4 + TB3） ==============

// 车辆可信分数（trustmirror VehicleTrust）
type VehicleTrustScore struct {
	Index     string `json:"index"`
	VehicleID string `json:"vehicle_id"`
	Score     string `json:"score"` // uint64 -> JSON 一般是字符串
	Time      string `json:"time"`
	Creator   string `json:"creator"`
}

func getVehicleTrustScore(vehicleID string) (float64, error) {
	baseURL := env("TB2_REST", "http://localhost:1317")
	url := baseURL + "/tbtwo/trustmirror/v1/vehicle_trust/" + vehicleID

	resp, err := http.Get(url)
	if err != nil {
		return 0, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("GET %s status %s", url, resp.Status)
	}

	var out struct {
		Record VehicleTrustScore `json:"vehicle_trust"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, fmt.Errorf("decode vehicle trust: %w", err)
	}

	score, err := strconv.ParseFloat(out.Record.Score, 64)
	if err != nil {
		return 0, fmt.Errorf("parse vehicle trust score %q: %w", out.Record.Score, err)
	}
	return score, nil
}

// 边缘节点可信分数（trustmirror EdgeTrust）
type EdgeTrustScore struct {
	Index    string `json:"index"`
	EdgeID   string `json:"edge_id"`
	RegionID string `json:"region_id"`
	Score    string `json:"score"`
	Time     string `json:"time"`
	Creator  string `json:"creator"`
}

func getEdgeTrustScoreList() ([]EdgeTrustScore, error) {
	baseURL := env("TB2_REST", "http://localhost:1317")
	url := baseURL + "/tbtwo/trustmirror/v1/edge_trust"

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s status %s", url, resp.Status)
	}

	var out struct {
		Records []EdgeTrustScore `json:"edge_trust"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode edge trust list: %w", err)
	}
	return out.Records, nil
}

// ============== 调度：先边缘，再云，最后边缘+云（本区域优先，不够再跨域） ==============

type scheduleCandidate struct {
	id    string
	score float64
	avail ResourceNeed
}

func selectBestSubsetV2(cands []scheduleCandidate, need ResourceNeed) []string {
	if len(cands) == 0 {
		return nil
	}

	sort.Slice(cands, func(i, j int) bool { return cands[i].score > cands[j].score })

	maxK := 12
	if len(cands) < maxK {
		maxK = len(cands)
	}

	bestMask := 0
	bestWaste := math.MaxFloat64
	bestCount := 0
	bestScoreSum := 0.0

	for mask := 1; mask < (1 << maxK); mask++ {
		sumCPU, sumGPU, sumMem := 0, 0, 0
		scoreSum := 0.0
		count := 0

		for i := 0; i < maxK; i++ {
			if mask&(1<<i) == 0 {
				continue
			}
			c := cands[i]
			sumCPU += c.avail.CPU
			sumGPU += c.avail.GPU
			sumMem += c.avail.Mem
			scoreSum += c.score
			count++
		}

		if sumCPU < need.CPU || sumGPU < need.GPU || sumMem < need.Mem {
			continue
		}

		overCPU := float64(sumCPU - need.CPU)
		overGPU := float64(sumGPU - need.GPU)
		overMem := float64(sumMem - need.Mem)
		waste := overCPU + 2*overGPU + overMem/4.0

		if waste < bestWaste ||
			(math.Abs(waste-bestWaste) < 1e-9 && (count < bestCount ||
				(count == bestCount && scoreSum > bestScoreSum))) {
			bestWaste = waste
			bestMask = mask
			bestCount = count
			bestScoreSum = scoreSum
		}
	}

	if bestMask == 0 {
		var (
			selected []string
			sumCPU   int
			sumGPU   int
			sumMem   int
		)
		for _, c := range cands {
			selected = append(selected, c.id)
			sumCPU += c.avail.CPU
			sumGPU += c.avail.GPU
			sumMem += c.avail.Mem
			if sumCPU >= need.CPU && sumGPU >= need.GPU && sumMem >= need.Mem {
				break
			}
		}
		if sumCPU < need.CPU || sumGPU < need.GPU || sumMem < need.Mem {
			return nil
		}
		return selected
	}

	selected := make([]string, 0, bestCount)
	for i := 0; i < maxK; i++ {
		if bestMask&(1<<i) == 0 {
			continue
		}
		selected = append(selected, cands[i].id)
	}
	return selected
}

// regionID: 当前任务所在区域
// minEdgeScore: 边缘节点参与调度的最低信誉分
func selectParticipantsV2(
	regionID string,
	edgeTrusts []EdgeTrustScore,
	nodes []NodeCapacityMirror,
	need ResourceNeed,
	minEdgeScore float64,
) ([]string, map[string]float64) {
	scoreMap := make(map[string]float64)
	capacity := toCapacityMap(nodes)

	// edge_id -> 可信分数
	trustScore := make(map[string]float64)
	for _, e := range edgeTrusts {
		s, err := strconv.ParseFloat(e.Score, 64)
		if err != nil {
			continue
		}
		trustScore[e.EdgeID] = s
	}

	buildCands := func(filter func(NodeCapacityMirror) bool) []scheduleCandidate {
		var out []scheduleCandidate
		for _, n := range nodes {
			if !filter(n) {
				continue
			}
			info, ok := capacity[n.NodeID]
			if !ok {
				continue
			}

			// 综合得分：算力 * (1 - 负载)
			capScore := float64(info.CPU) + 2*float64(info.GPU) + float64(info.Mem)/4.0
			loadFactor := 1 - info.Load
			if loadFactor < 0 {
				loadFactor = 0
			}
			score := capScore * loadFactor

			// 有效算力 = 物理算力 * (1 - 负载)，向上取整，原始>0 时至少为 1
			effRate := 1 - info.Load
			if effRate < 0 {
				effRate = 0
			}
			effCPU := int(math.Ceil(float64(info.CPU) * effRate))
			effGPU := int(math.Ceil(float64(info.GPU) * effRate))
			effMem := int(math.Ceil(float64(info.Mem) * effRate))
			if effCPU == 0 && info.CPU > 0 {
				effCPU = 1
			}
			if effGPU == 0 && info.GPU > 0 {
				effGPU = 1
			}
			if effMem == 0 && info.Mem > 0 {
				effMem = 1
			}

			out = append(out, scheduleCandidate{
				id:    n.NodeID,
				score: score,
				avail: ResourceNeed{
					CPU: effCPU,
					GPU: effGPU,
					Mem: effMem,
				},
			})
			scoreMap[n.NodeID] = score
		}
		return out
	}

	// 1) 本区域边缘：node_type == RSU && 同区域 && 信誉达标
	edgeCands := buildCands(func(n NodeCapacityMirror) bool {
		nodeType := strings.ToUpper(n.NodeType)
		if nodeType != "RSU" {
			return false
		}
		if n.RegionID != regionID {
			return false
		}
		s, ok := trustScore[n.NodeID]
		if !ok {
			return false
		}
		return s >= minEdgeScore
	})
	if selected := selectBestSubsetV2(edgeCands, need); selected != nil {
		return selected, scoreMap
	}

	// 2) 本区域云节点：node_type == CLOUD && 同区域
	cloudCands := buildCands(func(n NodeCapacityMirror) bool {
		nodeType := strings.ToUpper(n.NodeType)
		if nodeType != "CLOUD" {
			return false
		}
		return n.RegionID == regionID
	})
	if selected := selectBestSubsetV2(cloudCands, need); selected != nil {
		return selected, scoreMap
	}

	// 3) 本区域 边缘 + 云 一起
	localCands := append(edgeCands, cloudCands...)
	if selected := selectBestSubsetV2(localCands, need); selected != nil {
		return selected, scoreMap
	}

	// 4) 本区域总有效算力不足时，再把其它区域节点当“备份资源”一起考虑
	backupCands := buildCands(func(n NodeCapacityMirror) bool {
		return n.RegionID != regionID
	})
	allCands := append(localCands, backupCands...)
	if selected := selectBestSubsetV2(allCands, need); selected != nil {
		return selected, scoreMap
	}

	return nil, scoreMap
}

// ============== MPC 演示：秘密分享 + 多方求平均 ==============

func runLattigoMPC(speeds []float64, participantCount int) (float64, error) {
	if len(speeds) == 0 {
		return 0, fmt.Errorf("empty speeds")
	}
	if participantCount <= 0 {
		return 0, fmt.Errorf("invalid participant count")
	}

	// 拆分 share，份数 = 参与者数量
	shares := splitShares(speeds, participantCount)

	// 每个参与方处理自己的 share（求和）
	partials := make([]float64, len(shares))
	for i, s := range shares {
		sum := 0.0
		for _, v := range s {
			sum += v
		}
		partials[i] = sum
	}

	// 合并总和，再求平均
	total := 0.0
	for _, v := range partials {
		total += v
	}
	avg := total / float64(len(speeds))

	return avg, nil
}

// splitShares：把原始数据拆成 n 份（加法秘密共享），最后一份保证和相等
func splitShares(data []float64, n int) [][]float64 {
	if n <= 1 {
		return [][]float64{data}
	}
	shares := make([][]float64, n)
	for i := 0; i < n; i++ {
		shares[i] = make([]float64, len(data))
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for j, v := range data {
		sumRand := 0.0
		for i := 0; i < n-1; i++ {
			r := rng.Float64() * v
			shares[i][j] = r
			sumRand += r
		}
		shares[n-1][j] = v - sumRand
	}
	return shares
}

// ============== 把结果写回 TB2：MsgCollaborativeResult ==============

func submitCollaborativeResultToTB2(
	taskID, vehicleID, regionID string,
	participants []string,
	taskType, encScheme, resultHash, logsDigest string,
) error {
	from := env("TB2_FROM", "alice")
	chainID := env("TB2_CHAIN_ID", "tbtwo")
	keyringBackend := env("TB2_KEYRING", "test")

	participantsStr := strings.Join(participants, ",")

	args := []string{
		"tx", "collabtask", "collaborative-result",
		"--task-id", taskID,
		"--vehicle-id", vehicleID,
		"--region-id", regionID,
		"--participants", participantsStr,
		"--task-type", taskType,
		"--enc-scheme", encScheme,
		"--result-hash", resultHash,
		"--logs-digest", logsDigest,
		"--from", from,
		"--chain-id", chainID,
		"--keyring-backend", keyringBackend,
		"-y",
	}

	cmd := exec.Command("tbtwod", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Printf("running: %s %s", cmd.Path, strings.Join(args, " "))
	return cmd.Run()
}

// ============== HTTP 处理：统一流程入口 ==============

func handleTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req TaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.VehicleID == "" || req.RegionID == "" || len(req.Speeds) == 0 {
		http.Error(w, "vehicle_id, region_id, speeds are required", http.StatusBadRequest)
		return
	}
	if req.CpuNeed <= 0 || req.GpuNeed < 0 || req.MemNeed <= 0 {
		http.Error(w, "cpu_need>0, gpu_need>=0, mem_need>0 are required", http.StatusBadRequest)
		return
	}

	// 1. 车辆可信分数
	minVehicleScoreStr := env("MIN_VEHICLE_TRUST_SCORE", "60")
	minVehicleScore, err := strconv.ParseFloat(minVehicleScoreStr, 64)
	if err != nil {
		minVehicleScore = 60
	}
	vScore, err := getVehicleTrustScore(req.VehicleID)
	if err != nil {
		http.Error(w, "get vehicle trust failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	if vScore < minVehicleScore {
		http.Error(w, "vehicle trust score too low", http.StatusForbidden)
		return
	}

	// 2. 边缘节点可信分数
	edges, err := getEdgeTrustScoreList()
	if err != nil {
		http.Error(w, "get edge trust failed: "+err.Error(), http.StatusBadGateway)
		return
	}

	// 3. 节点算力（edge + cloud）
	capList, err := getNodeCapacityList()
	if err != nil {
		http.Error(w, "get node capacity failed: "+err.Error(), http.StatusBadGateway)
		return
	}

	// 4. 先本区域边缘，再本区域云，再本区域边缘+云，最后再加上其它区域节点
	minEdgeScoreStr := env("MIN_EDGE_TRUST_SCORE", "60")
	minEdgeScore, err := strconv.ParseFloat(minEdgeScoreStr, 64)
	if err != nil {
		minEdgeScore = 60
	}
	need := ResourceNeed{CPU: req.CpuNeed, GPU: req.GpuNeed, Mem: req.MemNeed}
	participants, scores := selectParticipantsV2(req.RegionID, edges, capList, need, minEdgeScore)
	if len(participants) == 0 {
		http.Error(w, "no eligible nodes (edge/cloud) for region "+req.RegionID, http.StatusServiceUnavailable)
		return
	}

	// 5. MPC 计算
	result, err := runLattigoMPC(req.Speeds, len(participants))
	if err != nil {
		http.Error(w, "run MPC failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 6. 结果哈希 & 日志摘要
	resultBytes, _ := json.Marshal(struct {
		VehicleID string    `json:"vehicle_id"`
		RegionID  string    `json:"region_id"`
		Speeds    []float64 `json:"speeds"`
		Result    float64   `json:"result"`
	}{
		VehicleID: req.VehicleID,
		RegionID:  req.RegionID,
		Speeds:    req.Speeds,
		Result:    result,
	})
	resultHash := sha256Hex(resultBytes)

	logsBytes := []byte(fmt.Sprintf("task for %s@%s at %s", req.VehicleID, req.RegionID, time.Now().Format(time.RFC3339)))
	logsDigest := sha256Hex(logsBytes)

	// 7. task_id（示例：vehicle + 时间戳）
	taskID := fmt.Sprintf("%s-%d", req.VehicleID, time.Now().UnixNano())

	// 8. 写回 TB2
	taskType := "driving_risk_demo"
	encScheme := "Lattigo-CKKS"
	if err := submitCollaborativeResultToTB2(
		taskID, req.VehicleID, req.RegionID, participants, taskType, encScheme, resultHash, logsDigest,
	); err != nil {
		http.Error(w, "submit result to TB2 failed: "+err.Error(), http.StatusBadGateway)
		return
	}

	resp := TaskResponse{
		TaskID:       taskID,
		Participants: participants,
		Result:       result,
		ResultHash:   resultHash,
		LogsDigest:   logsDigest,
		Scores:       scores,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// ============== 工具函数 ==============

func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// ============== main 入口 ==============

func main() {
	rand.Seed(time.Now().UnixNano())

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", handleTask)

	addr := env("MPC_SERVICE_ADDR", ":8080")
	log.Printf("TB2 MPC service listening on %s", addr)

	server := &http.Server{Addr: addr, Handler: logRequest(mux)}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("incoming %s %s", r.Method, r.URL.String())
		next.ServeHTTP(w, r)
	})
}
