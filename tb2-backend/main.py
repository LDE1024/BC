# TBGaaS/tb2-backend/main.py

from datetime import datetime, timezone
from typing import List, Dict, Any, Optional

import os
import requests
from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel

app = FastAPI()

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

# TB2 REST 入口（LCD 地址）
TB2_REST = os.getenv("TB2_REST", "http://localhost:1317")

# =================== Pydantic 模型 ===================

class Node(BaseModel):
    node_id: str
    region_id: str
    cpu: int
    gpu: int
    mem: int
    load: float
    reputation: int      # 这里用 EdgeTrust.score
    score: float         # 由算力 + 负载计算


class Task(BaseModel):
    task_id: str
    vehicle_id: str
    region_id: str
    participants_count: int
    participants: List[str]
    time: str
    status: str


class VehicleTask(BaseModel):
    task_id: str
    region_id: str
    participants_count: int
    participants: List[str]
    time: str
    status: str


class RegionSummary(BaseModel):
    region_id: str
    nodes_count: int
    vehicles_count: int
    tasks_count: int
    avg_load: float
    avg_reputation: float


class RegionNode(BaseModel):
    node_id: str
    cpu: int
    gpu: int
    mem: int
    load: float


class Road(BaseModel):
    road_id: str
    from_region: str
    to_region: str
    status: str


class RegionDetail(BaseModel):
    region_id: str
    nodes: List[RegionNode]
    roads: List[Road]
    tasks: List[Task]


class IdentityContext(BaseModel):
    vehicle_id: str
    home_chain_id: Optional[str]
    status: Optional[str]
    proof_hash: Optional[str]
    updated_at: Optional[str]


class VehicleDetail(BaseModel):
    vehicle_id: str
    trust_level: str
    updated_at: str                 # 车辆可信状态更新时间（TB4 镜像）
    current_region: Optional[str]
    last_road_id: Optional[str]
    identity: Optional[IdentityContext]
    tasks: List[VehicleTask]


class VehicleCrossSummary(BaseModel):
    vehicle_id: str
    current_region: Optional[str]
    last_road_id: Optional[str]
    source_region: Optional[str]      # 最近一次跨域的起始区域
    identity_status: Optional[str]    # 身份状态（ACTIVE 等）


class TrustParams(BaseModel):
    min_vehicle_trust_level: str
    min_edge_reputation: int
    max_reputation_age_seconds: int

# =================== 通用工具 ===================

def http_get(url: str, timeout: int = 3) -> Dict[str, Any]:
    try:
        r = requests.get(url, timeout=timeout)
        r.raise_for_status()
        return r.json()
    except requests.RequestException as e:
        raise HTTPException(status_code=502, detail=f"TB2 REST error: {e}")

# =================== capacitymirror / trustmirror（节点） ===================

def fetch_capacitymirror() -> List[Dict[str, Any]]:
    """
    节点算力信息（capacitymirror）：/tbtwo/capacitymirror/v1/node_capacity_mirror
    """
    url = f"{TB2_REST}/tbtwo/capacitymirror/v1/node_capacity_mirror"
    data = http_get(url)
    return data.get("node_capacity_mirror", [])


def fetch_edge_trust() -> List[Dict[str, Any]]:
    """
    边缘节点可信分数（trustmirror.EdgeTrust）：/tbtwo/trustmirror/v1/edge_trust
    """
    url = f"{TB2_REST}/tbtwo/trustmirror/v1/edge_trust"
    data = http_get(url)
    return data.get("edge_trust", [])


def build_nodes_from_tb2() -> List[Node]:
    """
    从 capacitymirror + edge_trust 聚合节点信息：
    - 所有有算力镜像的节点都展示
    - 边缘节点：有 edge_trust 记录则用 score，没记录默认为 0
    - 云节点：有 edge_trust 记录则用 score，没记录默认给一个较高分（比如 80）
    """
    caps = fetch_capacitymirror()
    reps = fetch_edge_trust()

    # node_id -> capacity
    cap_map: Dict[str, Dict[str, Any]] = {}
    for c in caps:
        node_id = c.get("node_id")
        if not node_id:
            continue
        try:
            cpu = int(c.get("cpu_cores", "0"))
            gpu = int(c.get("gpu_cores", "0"))
            mem = int(c.get("mem_gb", "0"))
            load = float(c.get("current_load", "0") or 0.0)
        except ValueError:
            cpu = gpu = mem = 0
            load = 0.0
        cap_map[node_id] = {
            "region_id": c.get("region_id"),
            "node_type": (c.get("node_type") or "").upper(),
            "cpu": cpu,
            "gpu": gpu,
            "mem": mem,
            "load": max(0.0, min(1.0, load)),
        }

    # edge_id -> score（可选）
    rep_map: Dict[str, int] = {}
    for e in reps:
        edge_id = e.get("edge_id")
        if not edge_id:
            continue
        try:
            rep_map[edge_id] = int(e.get("score", "0"))
        except ValueError:
            rep_map[edge_id] = 0

    nodes: List[Node] = []
    for node_id, cap in cap_map.items():
        node_type = cap["node_type"]
        cpu = cap["cpu"]
        gpu = cap["gpu"]
        mem = cap["mem"]
        load = cap["load"]

        # 云节点默认当可信：没有记录时给一个较高默认值，比如 80
        if "CLOUD" in node_type:
            reputation = rep_map.get(node_id, 80)
        else:
            # 非云节点：没有记录时显示 0
            reputation = rep_map.get(node_id, 0)

        cap_score = cpu + 2 * gpu + mem / 4.0
        score = cap_score * (1.0 - load)

        nodes.append(
            Node(
                node_id=node_id,
                region_id=cap["region_id"] or "",
                cpu=cpu,
                gpu=gpu,
                mem=mem,
                load=load,
                reputation=reputation,
                score=score,
            )
        )

    return nodes

# =================== collabtask（协同任务） ===================

def fetch_collaborative_tasks() -> List[Task]:
    url = f"{TB2_REST}/tbtwo/collabtask/v1/collaborative_task"
    data = http_get(url)
    records = data.get("collaborative_task", [])

    tasks: List[Task] = []
    for r in records:
        task_id = r.get("task_id") or r.get("index") or r.get("id") or ""
        if not task_id:
            continue
        vehicle_id = r.get("vehicle_id") or ""
        region_id = r.get("region_id") or ""
        participants_field = r.get("participants") or ""
        if isinstance(participants_field, str):
            participants = [p for p in participants_field.split(",") if p]
            participants_count = len(participants)
        elif isinstance(participants_field, list):
            participants_count = len(participants_field)
            participants = [str(p) for p in participants_field]
        else:
            participants_count = 0
            participants = []

        time = r.get("created_at") or r.get("time") or r.get("updated_at") or ""
        if not time and "-" in task_id:
            # mpc-service 生成的 task_id 后缀是纳秒时间戳
            try:
                nanos = int(task_id.split("-")[-1])
                time = datetime.fromtimestamp(nanos / 1e9, tz=timezone.utc).isoformat()
            except ValueError:
                pass
        status = r.get("status") or "UNKNOWN"

        tasks.append(
            Task(
                task_id=task_id,
                vehicle_id=vehicle_id,
                region_id=region_id,
                participants_count=participants_count,
                participants=participants,
                time=time,
                status=status,
            )
        )
    tasks.sort(key=lambda t: t.time or "", reverse=True)
    return tasks

# =================== trustmirror（车辆可信状态：分数版） ===================

def fetch_vehicle_trust(vehicle_id: str) -> Optional[Dict[str, Any]]:
    """
    新链 trustmirror.VehicleTrust：/vehicle_trust/{vehicle_id}
    字段：index, vehicle_id, score(uint64), time, creator
    这里为了兼容旧前端的 trust_level / updated_at，按照分数粗略映射：
      score>=80 -> HIGH, >=60 -> MEDIUM, else LOW。
    """
    url = f"{TB2_REST}/tbtwo/trustmirror/v1/vehicle_trust/{vehicle_id}"
    try:
        r = requests.get(url, timeout=3)
        if r.status_code == 404:
            return None
        r.raise_for_status()
        raw = r.json()
    except requests.RequestException as e:
        raise HTTPException(status_code=502, detail=f"TB2 REST error: {e}")

    vt = raw.get("vehicle_trust")
    if not vt:
        return None

    try:
        score = int(vt.get("score", 0))
    except ValueError:
        score = 0
    if score >= 80:
        level = "HIGH"
    elif score >= 60:
        level = "MEDIUM"
    else:
        level = "LOW"

    return {
        "vehicle_id": vt.get("vehicle_id", vehicle_id),
        "trust_level": level,
        "score": score,
        "updated_at": vt.get("time"),
    }

# =================== vehiclectx（车辆区域 / 跨域记录） ===================

def list_vehicle_regions() -> List[Dict[str, Any]]:
    """
    新链 vehiclectx.VehicleRegion：/vehiclectx/v1/vehicle_region
    """
    url = f"{TB2_REST}/tbtwo/vehiclectx/v1/vehicle_region"
    data = http_get(url)
    return data.get("vehicle_region") or []


def fetch_vehicle_region(vehicle_id: str) -> Optional[Dict[str, Any]]:
    """
    获取车辆当前区域（VehicleRegion 表）。
    """
    url = f"{TB2_REST}/tbtwo/vehiclectx/v1/vehicle_region/{vehicle_id}"
    r = requests.get(url, timeout=3)
    if r.status_code == 404:
        return None
    r.raise_for_status()
    body = r.json()
    rec = body.get("vehicle_region")
    if not rec:
        return None
    return {
        "vehicle_id": rec.get("vehicle_id"),
        "region_id": rec.get("region_id"),
        # VehicleRegion 里现在没有 last_road_id 字段，这里占位
        "last_road_id": rec.get("last_road_id"),
    }


def fetch_cross_region_records() -> List[Dict[str, Any]]:
    """
    新链 vehiclectx.CrossRegionRecord：/vehiclectx/v1/cross_region_record
    如果接口不存在或出错，直接返回 []，避免前端 502。
    """
    url = f"{TB2_REST}/tbtwo/vehiclectx/v1/cross_region_record"
    try:
        r = requests.get(url, timeout=3)
        if r.status_code == 404:
            return []
        r.raise_for_status()
        data = r.json()
    except requests.RequestException as e:
        print(f"[warn] fetch_cross_region_records failed: {e}")
        return []
    return data.get("cross_region_record") or []

# =================== trustmirror.Params ===================

def fetch_trust_params() -> TrustParams:
    """
    新链 trustmirror.Params 目前字段可能精简，这里做兼容：
      - min_vehicle_trust_level：默认空字符串
      - min_edge_reputation：默认 60
      - max_reputation_age_seconds：默认 3600
    """
    url = f"{TB2_REST}/tbtwo/trustmirror/v1/params"
    data = http_get(url)
    p = data.get("params", {})
    min_level = p.get("min_vehicle_trust_level", "")
    try:
        min_rep = int(p.get("min_edge_reputation", "60"))
    except ValueError:
        min_rep = 60
    try:
        max_age = int(p.get("max_reputation_age_seconds", "3600"))
    except ValueError:
        max_age = 3600
    return TrustParams(
        min_vehicle_trust_level=min_level,
        min_edge_reputation=min_rep,
        max_reputation_age_seconds=max_age,
    )

# =================== identityctx（跨域身份上下文） ===================

def fetch_identityctx(vehicle_id: str) -> IdentityContext:
    """
    如 identityctx 模块不存在或错误，返回空上下文，不影响前端展示。
    """
    url = f"{TB2_REST}/tbtwo/identityctx/v1/vehicle_identity_context/{vehicle_id}"
    try:
        r = requests.get(url, timeout=3)
        if r.status_code == 404:
            return IdentityContext(
                vehicle_id=vehicle_id,
                home_chain_id=None,
                status=None,
                proof_hash=None,
                updated_at=None,
            )
        r.raise_for_status()
        raw = r.json()
    except requests.RequestException as e:
        print(f"[warn] fetch_identityctx failed: {e}")
        return IdentityContext(
            vehicle_id=vehicle_id,
            home_chain_id=None,
            status=None,
            proof_hash=None,
            updated_at=None,
        )

    rec = raw.get("vehicle_identity_context") or raw.get("record") or raw
    return IdentityContext(
        vehicle_id=rec.get("vehicle_id", vehicle_id),
        home_chain_id=rec.get("home_chain_id"),
        status=rec.get("status"),
        proof_hash=rec.get("proof_hash"),
        updated_at=rec.get("updated_at"),
    )

# =================== 区域视图（暂未在前端用到，可保留） ===================

def compute_region_summaries(nodes: List[Node], tasks: List[Task]) -> List[RegionSummary]:
    region_ids = sorted({n.region_id for n in nodes})
    summaries: List[RegionSummary] = []
    for rid in region_ids:
        ns = [n for n in nodes if n.region_id == rid]
        ts = [t for t in tasks if t.region_id == rid]
        vehicles = {t.vehicle_id for t in ts if t.vehicle_id}
        if ns:
            avg_load = sum(n.load for n in ns) / len(ns)
            avg_rep = sum(n.reputation for n in ns) / len(ns)
        else:
            avg_load = 0.0
            avg_rep = 0.0
        summaries.append(
            RegionSummary(
                region_id=rid,
                nodes_count=len(ns),
                vehicles_count=len(vehicles),
                tasks_count=len(ts),
                avg_load=avg_load,
                avg_reputation=avg_rep,
            )
        )
    return summaries


def compute_region_detail(region_id: str, nodes: List[Node], tasks: List[Task], roads: List[Road]) -> RegionDetail:
    ns = [
        RegionNode(
            node_id=n.node_id,
            cpu=n.cpu,
            gpu=n.gpu,
            mem=n.mem,
            load=n.load,
        )
        for n in nodes
        if n.region_id == region_id
    ]
    rs = [r for r in roads if r.from_region == region_id or r.to_region == region_id]
    ts = [t for t in tasks if t.region_id == region_id]
    return RegionDetail(region_id=region_id, nodes=ns, roads=rs, tasks=ts)

# =================== 车辆视图（可信 + 区域 + 身份 + 任务） ===================

def compute_vehicle_detail(vehicle_id: str, tasks: List[Task]) -> VehicleDetail:
    # 车辆可信状态
    vt = fetch_vehicle_trust(vehicle_id)
    if vt is None:
        trust_level = "UNKNOWN"
        trust_updated = None
    else:
        trust_level = vt.get("trust_level", "UNKNOWN")
        trust_updated = vt.get("updated_at")

    # 该车参与的任务
    vtasks = [
        VehicleTask(
            task_id=t.task_id,
            region_id=t.region_id,
            participants_count=t.participants_count,
            participants=t.participants,
            time=t.time,
            status=t.status,
        )
        for t in tasks
        if t.vehicle_id == vehicle_id
    ]

    # 当前区域（VehicleRegion） + 最新跨域记录
    vr = fetch_vehicle_region(vehicle_id)
    records = fetch_cross_region_records()

    latest_rec: Optional[Dict[str, Any]] = None
    for rec in records:
        if rec.get("vehicle_id") != vehicle_id:
            continue
        t = rec.get("time") or ""
        if not latest_rec or (t and t > (latest_rec.get("time") or "")):
            latest_rec = rec

    # 当前区域：
    #   优先 VehicleRegion.region_id，如果没有，用最新跨域记录的 to_region
    if vr and vr.get("region_id"):
        current_region = vr.get("region_id")
    elif latest_rec:
        current_region = latest_rec.get("to_region")
    else:
        current_region = None

    # 最后道路：
    #   就是最新跨域记录的 via_road
    if latest_rec:
        last_road_id = latest_rec.get("via_road")
    else:
        last_road_id = None

    # 身份上下文：
    #   有跨域记录就认为身份验证通过 -> ACTIVE
    #   来源域 = 最新跨域记录的 from_region
    #   时间   = 最新跨域记录的 time
    identity = fetch_identityctx(vehicle_id)
    if latest_rec:
        identity.status = "ACTIVE"
        identity.home_chain_id = latest_rec.get("from_region")
        identity.updated_at = latest_rec.get("time")

    return VehicleDetail(
        vehicle_id=vehicle_id,
        trust_level=trust_level,
        updated_at=trust_updated or datetime.utcnow().isoformat(),
        current_region=current_region,
        last_road_id=last_road_id,
        identity=identity,
        tasks=vtasks,
    )

# =================== 跨域车辆列表（基于 cross_region_record） ===================

def build_cross_region_vehicles() -> List[VehicleCrossSummary]:
    """
    使用 vehiclectx.CrossRegionRecord 构建“最近有跨域行为”的车辆列表。
    """
    records = fetch_cross_region_records()
    # 以 vehicle_id 分组，取最新一条记录
    latest: Dict[str, Dict[str, Any]] = {}
    for rec in records:
        vid = rec.get("vehicle_id")
        if not vid:
            continue
        t = rec.get("time") or ""
        old = latest.get(vid)
        if not old or (t and t > old.get("time", "")):
            latest[vid] = rec

    out: List[VehicleCrossSummary] = []
    for vid, rec in latest.items():
        identity = fetch_identityctx(vid)
        # 有跨域记录就认为身份已验证 -> ACTIVE
        status = identity.status or "ACTIVE"
        out.append(
            VehicleCrossSummary(
                vehicle_id=vid,
                current_region=rec.get("to_region"),
                last_road_id=rec.get("via_road"),
                source_region=rec.get("from_region"),
                identity_status=status,
            )
        )
    return out

# =================== FastAPI 路由 ===================

@app.get("/api/nodes", response_model=List[Node])
def api_nodes():
    return build_nodes_from_tb2()


@app.get("/api/tasks", response_model=List[Task])
def api_tasks():
    return fetch_collaborative_tasks()


@app.get("/api/vehicles/cross-region", response_model=List[VehicleCrossSummary])
def api_vehicles_cross_region():
    return build_cross_region_vehicles()


@app.get("/api/vehicles/{vehicle_id}", response_model=VehicleDetail)
def api_vehicle_detail(vehicle_id: str):
    tasks = fetch_collaborative_tasks()
    return compute_vehicle_detail(vehicle_id, tasks)


@app.get("/api/identity/{vehicle_id}", response_model=IdentityContext)
def api_identity(vehicle_id: str):
    return fetch_identityctx(vehicle_id)


@app.get("/api/params/trust", response_model=TrustParams)
def api_trust_params():
    return fetch_trust_params()
