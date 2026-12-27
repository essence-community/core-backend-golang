#!/usr/bin/env python3
"""Перевод конфигов Node.js (t_*.yaml / t_*.toml / t_*.json) в application.yaml."""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any
from urllib.parse import unquote

try:
    import yaml
except ImportError:
    sys.exit("нужен PyYAML: python3 -m pip install pyyaml")

try:
    import tomli
except ImportError:
    tomli = None


TABLES = (
    "t_context",
    "t_providers",
    "t_plugins",
    "t_events",
    "t_schedulers",
    "t_servers",
    "t_query",
)

PLUGIN_MAP = {
    "admingate": "admin_gate",
    "admin_gate": "admin_gate",
    "coreauthpg": "core_auth",
    "coreauthoracle": "core_auth",
    "core_auth_pg": "core_auth",
    "core_auth_pg_auth_provider": "core_auth",
    "core_auth": "core_auth",
    "postgresqldb": "database",
    "oracledb": "database",
    "database": "database",
    "corepgcontext": "essence",
    "coreoraclecontext": "essence",
    "essence": "essence",
    "kubeprobe": "probe",
    "probe": "probe",
    "preparequery": "prepare_query",
    "prepare_query": "prepare_query",
    "jsonrowcolumnextractor": "json_row_column_extractor",
    "json_row_column_extractor": "json_row_column_extractor",
    "modulestorage": "module_storage",
    "module_storage": "module_storage",
    "patcher": "patcher",
    "corepglocalization": "core_localization",
    "coreoraclelocalization": "core_localization",
    "core_localization": "core_localization",
    "corepgnotification": "core_notification",
    "coreoraclenotification": "core_notification",
    "core_notification": "core_notification",
    "corepgsemaphore": "core_semaphore",
    "coreoraclesemaphore": "core_semaphore",
    "core_semaphore": "core_semaphore",
    "authmock": "mock_auth",
    "mock_auth": "mock_auth",
    "adauth": "ad_auth",
    "ad_auth": "ad_auth",
    "ad_auth_auth_provider": "ad_auth",
    "pkoauth": "pko_auth",
    "pko_auth": "pko_auth",
    "keycloakauth": "keycloak_auth",
    "keycloak_auth": "keycloak_auth",
    "tokenbearerauth": "keycloak_auth",
    "token_bearer_auth": "keycloak_auth",
    "token_bearer_auth_auth_provider": "keycloak_auth",
    "authcrmws": "crm_ws_auth",
    "auth_crm_ws": "crm_ws_auth",
    "auth_crm_ws_auth_provider": "crm_ws_auth",
    "crm_ws_auth": "crm_ws_auth",
    "redis": "redis",
    "proxytransparent": "proxy_transparent",
    "proxy_transparent": "proxy_transparent",
    "restessenceproxy": "rest_essence_proxy",
    "rest_essence_proxy": "rest_essence_proxy",
    "resttransformproxy": "rest_transform_proxy",
    "rest_transform_proxy": "rest_transform_proxy",
    "grpctransformproxy": "grpc_transform_proxy",
    "grpc_transform_proxy": "grpc_transform_proxy",
    "corepgintegrationcontext": "integration_context",
    "coreoracleintegrationcontext": "integration_context",
    "integration_context": "integration_context",
    "corepgintegration": "integration",
    "coreoracleintegration": "integration",
    "core-pg-integration": "integration",
    "core-oracle-integration": "integration",
    "core_pg_integration": "integration",
    "core_oracle_integration": "integration",
    "integration": "integration",
    "integration_provider": "integration",
    "checkessenceupdatepg": "check_essence_update",
    "checkessenceupdate": "check_essence_update",
    "check_essence_update": "check_essence_update",
    "reloadprovider": "reload_provider",
    "reload_provider": "reload_provider",
    "s3storage": "s3_storage",
    "s3_storage": "s3_storage",
    "assetsstorage": "assets_storage",
    "assets_storage": "assets_storage",
    "encoder": "encoder",
    "oparender": "opa_render",
    "opa_render": "opa_render",
    "extractorfiletojson": "extractor_file_to_json",
    "extractor_file_to_json": "extractor_file_to_json",
    "gridtoexcel": "grid_to_excel",
    "grid_to_excel": "grid_to_excel",
    "uspointegration": "uspo_integration",
    "uspo_integration": "uspo_integration",
    "essencereportintegration": "essence_report_integration",
    "essence_report_integration": "essence_report_integration",
    "pqaddeddefaultpaginationandfilter": "default_pagination",
    "pq_default_pagination": "default_pagination",
    "pq_default_pagination_data": "default_pagination",
    "default_pagination": "default_pagination",
    "mock": "mock",
}

# Node хранит sessionDuration в минутах; эти плагины читают длительность Go.
DURATION_PLUGINS = {
    "core_auth",
    "keycloak_auth",
    "ad_auth",
    "pko_auth",
}

TOKEN_BEARER_PLUGINS = {
    "tokenbearerauth",
    "token_bearer_auth",
    "token_bearer_auth_auth_provider",
}

DB_PLUGINS = {
    "database",
    "core_auth",
    "pko_auth",
    "essence",
    "integration_context",
    "integration",
    "core_localization",
    "core_semaphore",
    "core_notification",
    "check_essence_update",
}

DB_KEYS = {
    "connectString",
    "user",
    "password",
    "username",
    "poolMax",
    "poolMin",
    "poolPg",
    "idleTimeoutMillis",
    "connectionTimeoutMillis",
    "partRows",
    "setConnectionParam",
    "schema",
    "currentSchema",
    "core",
    "events",
    "poolAlias",
    "maxRows",
    "prefetchRows",
    "queueTimeout",
    "queryTimeout",
}

UNDERSCORE_PREFIXES = (
    "ck_r_",
    "ck_d_",
    "cct_",
    "ck_",
    "cv_",
    "cn_",
    "cl_",
    "cd_",
    "ct_",
    "cj_",
    "ca_",
    "cb_",
    "cr_",
    "cc_",
    "fv_",
    "fl_",
    "fn_",
)

CAMEL_PREFIXES = ("cv", "cn", "cl", "fv", "fl", "fn", "ck")

USER_KEYS = {
    "ck_id": "id",
    "cv_login": "login",
    "cv_password": "password",
    "ca_actions": "actions",
    "login": "login",
    "password": "password",
    "id": "id",
    "actions": "actions",
}

AUTHMOCK_ADMIN_ACTIONS = [
    453, 454, 455, 491, 492, 493, 494, 495, 496, 497, 498, 499, 500,
    501, 502, 503, 504, 505, 506, 507, 508, 509, 510, 511, 512, 513,
    514, 515, 516, 517, 518, 520, 521, 533, 534, 535, 536, 537, 538,
    539, 540, 541, 543, 544, 545, 546, 547, 548, 585, 586, 592, 593,
    594, 595, 596, 597, 608, 609, 610, 620, 621, 692, 693, 704, 705,
]
AUTHMOCK_VIEW_ACTIONS = [491, 497, 499, 511, 515, 533, 704, 692, 503]

CONNECT_RE = re.compile(
    r"^(?P<scheme>postgres(?:ql)?|oracle)://"
    r"(?:(?P<user>[^:@/]+)(?::(?P<password>[^@/]*))?@)?"
    r"(?P<host>[^/]+)"
    r"(?:/(?P<db>[^?]*))?"
    r"(?:\?(?P<query>.*))?$",
    re.IGNORECASE,
)


def warn(message: str) -> None:
    print(message, file=sys.stderr)


def as_bool(value: Any) -> bool:
    if isinstance(value, bool):
        return value
    if isinstance(value, (int, float)):
        return value != 0
    if isinstance(value, str):
        return value.strip().lower() in {"1", "true", "yes", "on"}
    return bool(value)


def parse_params(raw: Any) -> dict[str, Any]:
    if raw is None or raw == "":
        return {}
    if isinstance(raw, dict):
        return dict(raw)
    if isinstance(raw, str):
        text = raw.strip()
        if not text:
            return {}
        try:
            loaded = json.loads(text)
        except json.JSONDecodeError:
            warn("параметры не JSON, оставлены пустыми")
            return {}
        if isinstance(loaded, dict):
            return loaded
    return {}


def strip_key(key: str) -> str:
    for prefix in UNDERSCORE_PREFIXES:
        if key.startswith(prefix) and len(key) > len(prefix):
            return key[len(prefix) :]
    for prefix in CAMEL_PREFIXES:
        if key.startswith(prefix) and len(key) > len(prefix) and key[len(prefix)].isupper():
            rest = key[len(prefix) :]
            return rest[0].lower() + rest[1:]
    return key


def rename_tree(value: Any) -> Any:
    if isinstance(value, list):
        return [rename_tree(item) for item in value]
    if not isinstance(value, dict):
        return value
    out: dict[str, Any] = {}
    for key, item in value.items():
        out[strip_key(str(key))] = rename_tree(item)
    return out


def map_plugin(name: Any) -> str:
    raw = str(name or "").strip()
    key = raw.lower()
    mapped = PLUGIN_MAP.get(key)
    if mapped:
        return mapped
    compact = key.replace("-", "").replace("_", "")
    mapped = PLUGIN_MAP.get(compact)
    if mapped:
        return mapped
    warn(f"неизвестное имя плагина {raw!r}, оставлено как есть")
    return raw


def load_table(directory: Path, table: str) -> list[dict[str, Any]]:
    for ext in (".yaml", ".yml", ".toml", ".json"):
        path = directory / f"{table}{ext}"
        if path.is_file():
            return read_rows(path)
    return []


def read_rows(path: Path) -> list[dict[str, Any]]:
    text = path.read_text(encoding="utf-8")
    suffix = path.suffix.lower()
    if suffix in {".yaml", ".yml"}:
        loaded = yaml.safe_load(text) or []
    elif suffix == ".json":
        loaded = json.loads(text) if text.strip() else []
    elif suffix == ".toml":
        if tomli is None:
            sys.exit("нужен tomli: python3 -m pip install tomli")
        loaded = tomli.loads(text)
    else:
        loaded = []
    if isinstance(loaded, dict):
        loaded = loaded.get("data", loaded)
    if not isinstance(loaded, list):
        return []
    rows = []
    for item in loaded:
        if not isinstance(item, dict):
            continue
        if "$$indexCreated" in item and "ck_id" not in item and "cv_name" not in item:
            continue
        rows.append(item)
    return rows


def logger_level(directory: Path) -> str:
    path = directory / "logger.json"
    if not path.is_file():
        return "INFO"
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError:
        return "INFO"
    level = (
        data.get("loggers", {})
        .get("root", {})
        .get("level")
    )
    return str(level) if level else "INFO"


class DataSources:
    def __init__(self) -> None:
        self.items: list[dict[str, Any]] = []
        self.by_id: dict[tuple[Any, ...], str] = {}
        self.names: set[str] = set()

    def add(self, spec: dict[str, Any]) -> str:
        ident = identity(spec)
        if ident in self.by_id:
            name = self.by_id[ident]
            current = next(item for item in self.items if item["name"] == name)
            merge_pool(current, spec)
            return name
        name = unique_name(spec.get("hint") or "db", self.names)
        self.names.add(name)
        self.by_id[ident] = name
        item = {"name": name, "type": spec["type"]}
        if spec["type"] == "oracle":
            item["connectString"] = spec["connectString"]
            if spec.get("username"):
                item["user"] = spec["username"]
        else:
            item["url"] = spec["url"]
            if spec.get("username"):
                item["username"] = spec["username"]
        if spec.get("password") not in (None, ""):
            item["password"] = spec["password"]
        if spec.get("schema"):
            item["schema"] = spec["schema"]
        pool_max, pool_min = pool_keys(spec["type"])
        if spec.get("maxPool") is not None:
            item[pool_max] = spec["maxPool"]
        if spec.get("minPool") is not None:
            item[pool_min] = spec["minPool"]
        timeout = query_timeout_value(spec.get("queryTimeout"))
        if timeout is not None:
            item["queryTimeout"] = timeout
        self.items.append(item)
        return name


def identity(spec: dict[str, Any]) -> tuple[Any, ...]:
    if spec["type"] == "oracle":
        return (
            "oracle",
            spec.get("connectString") or "",
            spec.get("username") or "",
            spec.get("password") or "",
        )
    return (
        "postgresql",
        spec.get("url") or "",
        spec.get("username") or "",
        spec.get("password") or "",
        spec.get("schema") or "",
    )


def pool_keys(db_type: str) -> tuple[str, str]:
    if db_type == "oracle":
        return "poolMax", "poolMin"
    return "maxPool", "minPool"


DURATION_UNITS = (
    ("ns", 1e-9),
    ("us", 1e-6),
    ("µs", 1e-6),
    ("μs", 1e-6),
    ("ms", 1e-3),
    ("s", 1.0),
    ("m", 60.0),
    ("h", 3600.0),
)
DURATION_PART = re.compile(r"(\d+(?:\.\d+)?)(ns|us|µs|μs|ms|s|m|h)")


def query_timeout_seconds(value: Any) -> float | None:
    if isinstance(value, bool) or value is None:
        return None
    if isinstance(value, (int, float)):
        return float(value)
    text = str(value).strip()
    if not text:
        return None
    if re.fullmatch(r"[+-]?\d+(\.\d+)?", text):
        return float(text)
    sign = -1.0 if text.startswith("-") else 1.0
    rest = text[1:] if text[:1] in "+-" else text
    if not rest:
        return None
    total = 0.0
    matched = False
    while rest:
        match = DURATION_PART.match(rest)
        if not match:
            return None
        matched = True
        unit = match.group(2)
        factor = next(scale for name, scale in DURATION_UNITS if name == unit)
        total += float(match.group(1)) * factor
        rest = rest[match.end() :]
    return sign * total if matched else None


def query_timeout_value(value: Any) -> Any:
    if value in (None, ""):
        return None
    if isinstance(value, str) and not value.strip():
        return None
    return value


def merge_query_timeout(current: Any, incoming: Any) -> Any:
    incoming = query_timeout_value(incoming)
    if incoming is None:
        return query_timeout_value(current)
    current = query_timeout_value(current)
    if current is None:
        return incoming
    left = query_timeout_seconds(current)
    right = query_timeout_seconds(incoming)
    if left is None:
        return incoming if right is not None else current
    if right is None:
        return current
    return incoming if right > left else current


def merge_pool(current: dict[str, Any], spec: dict[str, Any]) -> None:
    pool_max, pool_min = pool_keys(str(current.get("type") or spec.get("type") or ""))
    if spec.get("maxPool") is not None:
        current[pool_max] = max(int(current.get(pool_max) or 0), int(spec["maxPool"]))
    if spec.get("minPool") is not None:
        prev = current.get(pool_min)
        current[pool_min] = int(spec["minPool"]) if prev is None else min(int(prev), int(spec["minPool"]))
    timeout = merge_query_timeout(current.get("queryTimeout"), spec.get("queryTimeout"))
    if timeout is None:
        current.pop("queryTimeout", None)
    else:
        current["queryTimeout"] = timeout


def unique_name(hint: str, used: set[str]) -> str:
    base = re.sub(r"[^A-Za-z0-9_]+", "_", hint).strip("_") or "db"
    name = base
    index = 2
    while name in used:
        name = f"{base}_{index}"
        index += 1
    return name


def plugin_is_oracle(plugin_name: str, raw_plugin: str, connect: str) -> bool:
    blob = f"{plugin_name} {raw_plugin} {connect}".lower()
    return "oracle" in blob or connect.lower().startswith("oracle:")


def parse_connect(connect: str, params: dict[str, Any], oracle: bool) -> dict[str, Any]:
    username = params.get("username", params.get("user"))
    password = params.get("password")
    schema = params.get("schema", params.get("currentSchema"))
    spec: dict[str, Any] = {
        "username": "" if username is None else str(username),
        "password": "" if password is None else str(password),
        "schema": "" if schema is None else str(schema),
        "maxPool": params.get("poolMax", params.get("maxPool")),
        "minPool": params.get("poolMin", params.get("minPool")),
        "queryTimeout": params.get("queryTimeout"),
    }
    match = CONNECT_RE.match(connect.strip())
    if oracle or (match and match.group("scheme").lower() == "oracle"):
        spec["type"] = "oracle"
        spec["connectString"] = connect.strip()
        if match:
            if match.group("user") and not spec["username"]:
                spec["username"] = unquote(match.group("user"))
            if match.group("password") is not None and spec["password"] == "":
                spec["password"] = unquote(match.group("password"))
            spec["hint"] = match.group("db") or match.group("host") or "oracle"
        else:
            spec["hint"] = "oracle"
        return spec

    spec["type"] = "postgresql"
    if match:
        if match.group("user") and not spec["username"]:
            spec["username"] = unquote(match.group("user"))
        if match.group("password") is not None and spec["password"] == "":
            spec["password"] = unquote(match.group("password"))
        host = match.group("host")
        database = match.group("db") or ""
        query = match.group("query")
        url = f"postgres://{host}/{database}"
        if query:
            url += f"?{query}"
        spec["url"] = url
        spec["hint"] = database or "db"
        return spec

    spec["url"] = connect.strip()
    spec["hint"] = "db"
    return spec


def typeorm_connect(store: dict[str, Any]) -> dict[str, Any] | None:
    host = store.get("host")
    database = store.get("database")
    if not host or not database:
        return None
    port = store.get("port") or 5432
    db_type = str(store.get("type") or "postgres").lower()
    username = store.get("username") or store.get("user") or ""
    password = store.get("password") or ""
    if "oracle" in db_type:
        return {
            "type": "oracle",
            "connectString": f"{host}:{port}/{database}",
            "username": str(username),
            "password": str(password),
            "hint": str(database),
        }
    return {
        "type": "postgresql",
        "url": f"postgres://{host}:{port}/{database}",
        "username": str(username),
        "password": str(password),
        "schema": str(store.get("schema") or ""),
        "hint": str(database),
    }


def extract_db(params: dict[str, Any], plugin_name: str, raw_plugin: str, sources: DataSources) -> dict[str, Any]:
    connect = params.get("connectString")
    if not connect:
        return params
    spec = parse_connect(str(connect), params, plugin_is_oracle(plugin_name, raw_plugin, str(connect)))
    name = sources.add(spec)
    cleaned = {key: value for key, value in params.items() if key not in DB_KEYS}
    cleaned["db"] = {"dataSource": name}
    return cleaned


def convert_users(value: Any) -> Any:
    rows = value
    if isinstance(value, str):
        text = value.strip()
        if not text:
            return []
        try:
            rows = json.loads(text)
        except json.JSONDecodeError:
            return value
    if not isinstance(rows, list):
        return value
    out = []
    for row in rows:
        if not isinstance(row, dict):
            out.append(row)
            continue
        item = {}
        for key, field in row.items():
            item[USER_KEYS.get(str(key), strip_key(str(key)))] = field
        out.append(item)
    return out


def convert_mock_auth(params: dict[str, Any]) -> dict[str, Any]:
    if "users" in params:
        params = dict(params)
        params["users"] = convert_users(params["users"])
        return params
    users = []
    if params.get("adminUser"):
        users.append(
            {
                "id": "1",
                "login": params["adminUser"],
                "password": params.get("adminPassword") or "",
                "actions": AUTHMOCK_ADMIN_ACTIONS,
            }
        )
    if params.get("viewUser"):
        users.append(
            {
                "id": "2",
                "login": params["viewUser"],
                "password": params["viewUser"],
                "actions": AUTHMOCK_VIEW_ACTIONS,
            }
        )
    if not users:
        return params
    cleaned = {
        key: value
        for key, value in params.items()
        if key not in {"adminUser", "adminPassword", "viewUser"}
    }
    cleaned["users"] = users
    return cleaned


def minutes_duration(value: Any) -> Any:
    if isinstance(value, bool) or value is None:
        return value
    if isinstance(value, (int, float)):
        return f"{int(value)}m" if float(value) == int(value) else f"{value}m"
    if isinstance(value, str) and re.fullmatch(r"\d+(\.\d+)?", value.strip()):
        return value.strip() + "m"
    return value


def pair_map(value: Any) -> dict[str, str] | None:
    if isinstance(value, dict):
        return {str(key): "" if item is None else str(item) for key, item in value.items()}
    if not isinstance(value, list):
        return None
    out: dict[str, str] = {}
    for row in value:
        if isinstance(row, dict) and row.get("key") not in (None, ""):
            item = row.get("value")
            out[str(row["key"])] = "" if item is None else str(item)
    return out


def convert_rest_transform(params: dict[str, Any]) -> dict[str, Any]:
    params = dict(params)
    for key, encrypt in (("extraParam", "extraParamEncrypt"), ("extraHeaderIn", "extraHeaderInEncrypt")):
        if key not in params and encrypt not in params:
            continue
        merged: dict[str, str] = {}
        for src in (key, encrypt):
            mapped = pair_map(params.get(src))
            if mapped:
                merged.update(mapped)
        params[key] = merged
        params.pop(encrypt, None)
    headers = params.get("defaultIncludeHeader")
    if isinstance(headers, list):
        names = []
        for row in headers:
            if isinstance(row, dict) and row.get("key"):
                names.append(str(row["key"]))
            elif isinstance(row, str) and row:
                names.append(row)
        params["defaultIncludeHeader"] = ",".join(names)
    return params


def convert_https_agent(params: dict[str, Any]) -> dict[str, Any]:
    """httpsAgent остаётся JSON-строкой: ca, cert и key — путь или сам сертификат."""
    if "httpsAgent" not in params:
        return params
    raw = params["httpsAgent"]
    if isinstance(raw, dict):
        params = dict(params)
        params["httpsAgent"] = json.dumps(raw, ensure_ascii=False)
    return params


def convert_redis(params: dict[str, Any]) -> dict[str, Any]:
    if params.get("url") or not params.get("host"):
        return params
    params = dict(params)
    params["url"] = f"redis://{params['host']}:{params.get('port') or 6379}"
    return params


def convert_user_info_map(params: dict[str, Any]) -> dict[str, Any]:
    rows = params.get("mapKeyCloakUserInfo")
    if not isinstance(rows, list):
        return params
    out = []
    for row in rows:
        if not isinstance(row, dict):
            out.append(row)
            continue
        item = dict(row)
        if "inKey" not in item and "in" in item:
            item["inKey"] = item.pop("in")
        if "outKey" not in item and "out" in item:
            item["outKey"] = item.pop("out")
        out.append(item)
    params = dict(params)
    params["mapKeyCloakUserInfo"] = out
    return params


def helmet_config(raw: Any) -> dict[str, Any]:
    if isinstance(raw, dict):
        return raw
    if isinstance(raw, str) and raw.strip():
        try:
            parsed = json.loads(raw)
        except json.JSONDecodeError:
            return {}
        if isinstance(parsed, dict):
            return parsed
    return {}


def convert_parameter(
    raw: Any,
    plugin_name: str,
    raw_plugin: str,
    sources: DataSources,
) -> dict[str, Any]:
    params = rename_tree(parse_params(raw))
    params.pop("defaultUseMacros", None)
    if "lvl_logger" in params and "lvlLogger" not in params:
        params["lvlLogger"] = params.pop("lvl_logger")
    elif "lvl_logger" in params:
        params.pop("lvl_logger")
    if plugin_name == "mock_auth":
        params = convert_mock_auth(params)
    if plugin_name == "mock_auth" and "users" in params:
        params["users"] = convert_users(params["users"])
    if plugin_name == "essence" and "disableCache" in params:
        params["enableCache"] = not as_bool(params.pop("disableCache"))
    if plugin_name == "keycloak_auth":
        params = convert_user_info_map(params)
    if plugin_name == "rest_transform_proxy":
        params = convert_rest_transform(params)
    if plugin_name == "redis":
        params = convert_redis(params)
    params = convert_https_agent(params)
    if str(raw_plugin).lower() in TOKEN_BEARER_PLUGINS:
        params["isTokenBearer"] = True
    if plugin_name in DURATION_PLUGINS and "sessionDuration" in params:
        params["sessionDuration"] = minutes_duration(params["sessionDuration"])
    if plugin_name in DB_PLUGINS or params.get("connectString"):
        params = extract_db(params, plugin_name, raw_plugin, sources)
    return params


def cookie_from_session(session: dict[str, Any]) -> dict[str, Any]:
    cookie = session.get("cookie")
    out: dict[str, Any] = {}
    if isinstance(cookie, dict):
        for key in ("name", "path", "domain", "maxAge", "secure", "httpOnly", "sameSite", "partitioned"):
            if key in cookie:
                out[key] = cookie[key]
    if "name" not in out and session.get("name"):
        out["name"] = session["name"]
    return out


def session_store(params: dict[str, Any], sources: DataSources) -> dict[str, Any] | None:
    session = params.get("paramSession")
    if not isinstance(session, dict):
        return None
    store: dict[str, Any] = {}
    cookie = cookie_from_session(session)
    if cookie:
        store["cookie"] = cookie
    type_store = str(session.get("typeStore") or "").lower()
    typeorm = session.get("typeorm")
    if type_store == "typeorm" and isinstance(typeorm, dict):
        spec = typeorm_connect(typeorm)
        if spec:
            store["plugin"] = "database"
            store["db"] = {"dataSource": sources.add(spec)}
    return store or None


def convert_context(row: dict[str, Any], sources: DataSources) -> dict[str, Any]:
    raw_plugin = row.get("ck_d_plugin")
    plugin_name = map_plugin(raw_plugin)
    params = convert_parameter(row.get("cct_params"), plugin_name, str(raw_plugin or ""), sources)
    item: dict[str, Any] = {
        "name": row.get("ck_id"),
        "path": row.get("cv_path"),
        "plugin": plugin_name,
    }
    store = session_store(params, sources)
    params.pop("paramSession", None)
    params.pop("attachmentType", None)
    if store:
        item["sessionStore"] = store
    for key in ("maxFileSize", "maxLogParamLen", "maxPostSize", "lvlLogger"):
        if key in params:
            item[key] = params.pop(key)
    if "enableCors" in params:
        item["enableCors"] = params.pop("enableCors")
    if "cors" in params:
        item["cors"] = params.pop("cors")
    if "enableHelmet" in params:
        item["enableHelmet"] = params.pop("enableHelmet")
    if "helmet" in params or "enableHelmet" in item:
        item["helmet"] = helmet_config(params.pop("helmet", None))
    item["parameter"] = params
    return item


def convert_provider(row: dict[str, Any], sources: DataSources) -> dict[str, Any]:
    raw_plugin = row.get("ck_d_plugin")
    plugin_name = map_plugin(raw_plugin)
    item: dict[str, Any] = {
        "name": row.get("ck_id"),
        "plugin": plugin_name,
    }
    if row.get("ck_context"):
        item["context"] = row["ck_context"]
    if "cl_autoload" in row and not as_bool(row["cl_autoload"]):
        item["disable"] = True
    params = convert_parameter(row.get("cct_params"), plugin_name, str(raw_plugin or ""), sources)
    for key in ("defaultNeedSession", "defaultType", "needSession", "type", "useMacros"):
        params.pop(key, None)
    item["parameter"] = params
    return item


def convert_data(row: dict[str, Any], sources: DataSources) -> dict[str, Any]:
    raw_plugin = row.get("ck_d_plugin")
    plugin_name = map_plugin(raw_plugin)
    item: dict[str, Any] = {
        "name": row.get("cv_name") or row.get("ck_id"),
        "plugin": plugin_name,
    }
    if row.get("ck_context"):
        item["context"] = row["ck_context"]
    if row.get("ck_d_provider"):
        item["provider"] = row["ck_d_provider"]
    if "cl_required" in row:
        item["require"] = as_bool(row["cl_required"])
    if "cl_default" in row:
        item["default"] = as_bool(row["cl_default"])
    if row.get("cn_order") is not None:
        item["order"] = row["cn_order"]
    item["parameter"] = convert_parameter(row.get("cct_params"), plugin_name, str(raw_plugin or ""), sources)
    return item


def convert_event(row: dict[str, Any], sources: DataSources) -> dict[str, Any]:
    raw_plugin = row.get("ck_d_plugin")
    plugin_name = map_plugin(raw_plugin)
    return {
        "name": row.get("ck_id"),
        "plugin": plugin_name,
        "parameter": convert_parameter(row.get("cct_params"), plugin_name, str(raw_plugin or ""), sources),
    }


SHEDLOCK_KEYS = ("table", "idField", "hostField", "dateField", "lockInterval")


def lock_interval(value: Any) -> Any:
    if isinstance(value, bool) or value is None:
        return value
    if isinstance(value, (int, float)):
        return f"{int(value)}s" if float(value) == int(value) else f"{value}s"
    text = str(value).strip()
    if re.fullmatch(r"\d+(\.\d+)?", text):
        return text + "s"
    return text


def shedlock_block(raw: Any, sources: DataSources, plugin_name: str, raw_plugin: str) -> dict[str, Any] | None:
    if raw in (None, ""):
        return None
    if isinstance(raw, str):
        text = raw.strip()
        if not text:
            return None
        try:
            raw = json.loads(text)
        except json.JSONDecodeError:
            warn("shedlock не JSON, секция пропущена")
            return None
    if not isinstance(raw, dict):
        return None
    block = rename_tree(raw)
    out: dict[str, Any] = {}
    db = block.get("db")
    connect = None
    spec_params: dict[str, Any] = block
    if isinstance(db, dict):
        connect = db.get("connectString")
        spec_params = db
        if db.get("dataSource"):
            out["db"] = {"dataSource": db["dataSource"]}
    elif isinstance(db, str) and db.strip():
        out["db"] = {"dataSource": db.strip()}
    if not connect:
        connect = block.get("connectString")
    if connect and "db" not in out:
        spec = parse_connect(
            str(connect),
            spec_params,
            plugin_is_oracle(plugin_name, raw_plugin, str(connect)),
        )
        out["db"] = {"dataSource": sources.add(spec)}
    for key in SHEDLOCK_KEYS:
        if block.get(key) in (None, ""):
            continue
        out[key] = lock_interval(block[key]) if key == "lockInterval" else block[key]
    return out or None


def convert_scheduler(row: dict[str, Any], sources: DataSources) -> dict[str, Any]:
    raw_plugin = row.get("ck_d_plugin")
    plugin_name = map_plugin(raw_plugin)
    item: dict[str, Any] = {
        "name": row.get("ck_id"),
        "plugin": plugin_name,
        "enable": as_bool(row.get("cl_enable", True)),
    }
    if row.get("cv_cron"):
        item["cron"] = row["cv_cron"]
    params = convert_parameter(row.get("cct_params"), plugin_name, str(raw_plugin or ""), sources)
    raw_lock = row.get("shedlock", row.get("cct_shedlock"))
    if raw_lock in (None, ""):
        raw_lock = params.pop("shedlock", None)
    else:
        params.pop("shedlock", None)
    lock = shedlock_block(raw_lock, sources, plugin_name, str(raw_plugin or ""))
    if lock:
        item["shedlock"] = lock
    item["parameter"] = params
    return item


def convert_server(row: dict[str, Any]) -> dict[str, Any]:
    item = {"name": row.get("ck_id")}
    if row.get("cv_ip"):
        item["addr"] = row["cv_ip"]
    if row.get("cn_port") is not None:
        item["port"] = row["cn_port"]
    return item


def fill_probe(contexts: list[dict[str, Any]], sources: DataSources) -> None:
    names = [item["name"] for item in sources.items]
    if not names:
        return
    for item in contexts:
        if item.get("plugin") != "probe":
            continue
        params = item.setdefault("parameter", {})
        for key in ("readinessDataSource", "livenessDataSource", "startupDataSource"):
            if not params.get(key):
                params[key] = list(names)


def convert_dir(directory: Path) -> dict[str, Any]:
    if not directory.is_dir():
        raise SystemExit(f"нет каталога {directory}")
    sources = DataSources()
    contexts = [convert_context(row, sources) for row in load_table(directory, "t_context")]
    providers = [convert_provider(row, sources) for row in load_table(directory, "t_providers")]
    data = [convert_data(row, sources) for row in load_table(directory, "t_plugins")]
    events = [convert_event(row, sources) for row in load_table(directory, "t_events")]
    schedulers = [convert_scheduler(row, sources) for row in load_table(directory, "t_schedulers")]
    servers = [convert_server(row) for row in load_table(directory, "t_servers")]
    queries = load_table(directory, "t_query")
    if queries:
        warn(f"t_query: {len(queries)} записей пропущены, в application.yaml их нет")
    fill_probe(contexts, sources)

    plugin: dict[str, Any] = {}
    if contexts:
        plugin["context"] = contexts
    if providers:
        plugin["provider"] = providers
    if data:
        plugin["data"] = data
    if events:
        plugin["event"] = events
    if schedulers:
        plugin["scheduler"] = schedulers

    result: dict[str, Any] = {
        "server": {"loggerLevel": logger_level(directory)},
    }
    if sources.items:
        result["dataSource"] = sources.items
    if servers:
        result["cluster"] = {"enable": False, "servers": servers}
    if plugin:
        result["plugin"] = plugin
    return result


def yaml_scalar(value: Any) -> str:
    if value is True:
        return "true"
    if value is False:
        return "false"
    if value is None:
        return "null"
    if isinstance(value, (int, float)) and not isinstance(value, bool):
        return str(value)
    text = str(value)
    if text == "" or re.search(r"""[:#{}[\],&*?|<>=!%@`'"\\]""", text) or text.strip() != text:
        return json.dumps(text, ensure_ascii=False)
    if text.lower() in {"true", "false", "null", "yes", "no", "on", "off"}:
        return json.dumps(text, ensure_ascii=False)
    if re.fullmatch(r"-?\d+(\.\d+)?", text):
        return json.dumps(text, ensure_ascii=False)
    return text


def dump_yaml(value: Any, indent: int = 0) -> list[str]:
    pad = "  " * indent
    if isinstance(value, dict):
        if not value:
            return [pad + "{}"]
        lines: list[str] = []
        for key, item in value.items():
            if isinstance(item, (dict, list)):
                if item == {} or item == []:
                    empty = "{}" if isinstance(item, dict) else "[]"
                    lines.append(f"{pad}{key}: {empty}")
                else:
                    lines.append(f"{pad}{key}:")
                    lines.extend(dump_yaml(item, indent + 1))
            else:
                lines.append(f"{pad}{key}: {yaml_scalar(item)}")
        return lines
    if isinstance(value, list):
        if not value:
            return [pad + "[]"]
        lines = []
        for item in value:
            if isinstance(item, dict):
                first = True
                nested = dump_yaml(item, indent + 1)
                for line in nested:
                    if first:
                        lines.append(pad + "- " + line[(indent + 1) * 2 :])
                        first = False
                    else:
                        lines.append(line)
            elif isinstance(item, list):
                lines.append(pad + "-")
                lines.extend(dump_yaml(item, indent + 1))
            else:
                lines.append(f"{pad}- {yaml_scalar(item)}")
        return lines
    return [pad + yaml_scalar(value)]


def main() -> None:
    parser = argparse.ArgumentParser(description="Перевод конфигов Node.js в application.yaml")
    parser.add_argument("config_dir", help="каталог со старыми t_*.yaml / t_*.toml")
    parser.add_argument("-o", "--output", help="файл application.yaml, иначе stdout")
    args = parser.parse_args()
    result = convert_dir(Path(args.config_dir))
    text = "\n".join(dump_yaml(result)) + "\n"
    if args.output:
        Path(args.output).write_text(text, encoding="utf-8")
    else:
        sys.stdout.write(text)


if __name__ == "__main__":
    main()
