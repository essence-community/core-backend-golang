#!/usr/bin/env node
"use strict";

// Перевод конфигов Node.js (t_*.yaml / t_*.toml / t_*.json) в application.yaml.

const fs = require("fs");
const path = require("path");

let yaml;
try {
  yaml = require("js-yaml");
} catch (err) {
  console.error("нужен js-yaml: npm install -g js-yaml");
  process.exit(1);
}

const TABLES = [
  "t_context",
  "t_providers",
  "t_plugins",
  "t_events",
  "t_schedulers",
  "t_servers",
  "t_query",
];

const PLUGIN_MAP = {
  admingate: "admin_gate",
  admin_gate: "admin_gate",
  coreauthpg: "core_auth",
  coreauthoracle: "core_auth",
  core_auth_pg: "core_auth",
  core_auth_pg_auth_provider: "core_auth",
  core_auth: "core_auth",
  postgresqldb: "database",
  oracledb: "database",
  database: "database",
  corepgcontext: "essence",
  coreoraclecontext: "essence",
  essence: "essence",
  kubeprobe: "probe",
  probe: "probe",
  preparequery: "prepare_query",
  prepare_query: "prepare_query",
  jsonrowcolumnextractor: "json_row_column_extractor",
  json_row_column_extractor: "json_row_column_extractor",
  modulestorage: "module_storage",
  module_storage: "module_storage",
  patcher: "patcher",
  corepglocalization: "core_localization",
  coreoraclelocalization: "core_localization",
  core_localization: "core_localization",
  corepgnotification: "core_notification",
  coreoraclenotification: "core_notification",
  core_notification: "core_notification",
  corepgsemaphore: "core_semaphore",
  coreoraclesemaphore: "core_semaphore",
  core_semaphore: "core_semaphore",
  authmock: "mock_auth",
  mock_auth: "mock_auth",
  adauth: "ad_auth",
  ad_auth: "ad_auth",
  ad_auth_auth_provider: "ad_auth",
  pkoauth: "pko_auth",
  pko_auth: "pko_auth",
  keycloakauth: "keycloak_auth",
  keycloak_auth: "keycloak_auth",
  tokenbearerauth: "keycloak_auth",
  token_bearer_auth: "keycloak_auth",
  token_bearer_auth_auth_provider: "keycloak_auth",
  authcrmws: "crm_ws_auth",
  auth_crm_ws: "crm_ws_auth",
  auth_crm_ws_auth_provider: "crm_ws_auth",
  crm_ws_auth: "crm_ws_auth",
  redis: "redis",
  proxytransparent: "proxy_transparent",
  proxy_transparent: "proxy_transparent",
  restessenceproxy: "rest_essence_proxy",
  rest_essence_proxy: "rest_essence_proxy",
  resttransformproxy: "rest_transform_proxy",
  rest_transform_proxy: "rest_transform_proxy",
  grpctransformproxy: "grpc_transform_proxy",
  grpc_transform_proxy: "grpc_transform_proxy",
  corepgintegrationcontext: "integration_context",
  coreoracleintegrationcontext: "integration_context",
  integration_context: "integration_context",
  corepgintegration: "integration",
  coreoracleintegration: "integration",
  "core-pg-integration": "integration",
  "core-oracle-integration": "integration",
  core_pg_integration: "integration",
  core_oracle_integration: "integration",
  integration: "integration",
  integration_provider: "integration",
  checkessenceupdatepg: "check_essence_update",
  checkessenceupdate: "check_essence_update",
  check_essence_update: "check_essence_update",
  reloadprovider: "reload_provider",
  reload_provider: "reload_provider",
  s3storage: "s3_storage",
  s3_storage: "s3_storage",
  assetsstorage: "assets_storage",
  assets_storage: "assets_storage",
  encoder: "encoder",
  oparender: "opa_render",
  opa_render: "opa_render",
  extractorfiletojson: "extractor_file_to_json",
  extractor_file_to_json: "extractor_file_to_json",
  gridtoexcel: "grid_to_excel",
  grid_to_excel: "grid_to_excel",
  uspointegration: "uspo_integration",
  uspo_integration: "uspo_integration",
  essencereportintegration: "essence_report_integration",
  essence_report_integration: "essence_report_integration",
  pqaddeddefaultpaginationandfilter: "default_pagination",
  pq_default_pagination: "default_pagination",
  pq_default_pagination_data: "default_pagination",
  default_pagination: "default_pagination",
  mock: "mock",
};

// Node хранит sessionDuration в минутах; эти плагины читают длительность Go.
const DURATION_PLUGINS = new Set(["core_auth", "keycloak_auth", "ad_auth", "pko_auth"]);

const TOKEN_BEARER_PLUGINS = new Set([
  "tokenbearerauth",
  "token_bearer_auth",
  "token_bearer_auth_auth_provider",
]);

const DB_PLUGINS = new Set([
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
]);

const DB_KEYS = new Set([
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
]);

const UNDERSCORE_PREFIXES = [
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
];

const CAMEL_PREFIXES = ["cv", "cn", "cl", "fv", "fl", "fn", "ck"];

const USER_KEYS = {
  ck_id: "id",
  cv_login: "login",
  cv_password: "password",
  ca_actions: "actions",
  login: "login",
  password: "password",
  id: "id",
  actions: "actions",
};

const AUTHMOCK_ADMIN_ACTIONS = [
  453, 454, 455, 491, 492, 493, 494, 495, 496, 497, 498, 499, 500,
  501, 502, 503, 504, 505, 506, 507, 508, 509, 510, 511, 512, 513,
  514, 515, 516, 517, 518, 520, 521, 533, 534, 535, 536, 537, 538,
  539, 540, 541, 543, 544, 545, 546, 547, 548, 585, 586, 592, 593,
  594, 595, 596, 597, 608, 609, 610, 620, 621, 692, 693, 704, 705,
];
const AUTHMOCK_VIEW_ACTIONS = [491, 497, 499, 511, 515, 533, 704, 692, 503];

const CONNECT_RE =
  /^(?<scheme>postgres(?:ql)?|oracle):\/\/(?:(?<user>[^:@/]+)(?::(?<password>[^@/]*))?@)?(?<host>[^/]+)(?:\/(?<db>[^?]*))?(?:\?(?<query>.*))?$/i;

function warn(message) {
  console.error(message);
}

function asBool(value) {
  if (typeof value === "boolean") return value;
  if (typeof value === "number") return value !== 0;
  if (typeof value === "string") {
    return ["1", "true", "yes", "on"].includes(value.trim().toLowerCase());
  }
  return Boolean(value);
}

function parseParams(raw) {
  if (raw == null || raw === "") return {};
  if (typeof raw === "object" && !Array.isArray(raw)) return {...raw};
  if (typeof raw === "string") {
    const text = raw.trim();
    if (!text) return {};
    try {
      const loaded = JSON.parse(text);
      if (loaded && typeof loaded === "object" && !Array.isArray(loaded)) return loaded;
    } catch (err) {
      warn("параметры не JSON, оставлены пустыми");
      return {};
    }
  }
  return {};
}

function stripKey(key) {
  for (const prefix of UNDERSCORE_PREFIXES) {
    if (key.startsWith(prefix) && key.length > prefix.length) {
      return key.slice(prefix.length);
    }
  }
  for (const prefix of CAMEL_PREFIXES) {
    if (key.startsWith(prefix) && key.length > prefix.length && key[prefix.length] === key[prefix.length].toUpperCase() && key[prefix.length] !== key[prefix.length].toLowerCase()) {
      const rest = key.slice(prefix.length);
      return rest[0].toLowerCase() + rest.slice(1);
    }
  }
  return key;
}

function renameTree(value) {
  if (Array.isArray(value)) return value.map(renameTree);
  if (!value || typeof value !== "object") return value;
  const out = {};
  for (const [key, item] of Object.entries(value)) {
    out[stripKey(String(key))] = renameTree(item);
  }
  return out;
}

function mapPlugin(name) {
  const raw = String(name || "").trim();
  const key = raw.toLowerCase();
  const mapped = PLUGIN_MAP[key] || PLUGIN_MAP[key.replace(/[-_]/g, "")];
  if (mapped) return mapped;
  warn(`неизвестное имя плагина ${JSON.stringify(raw)}, оставлено как есть`);
  return raw;
}

function parseTomlValue(raw) {
  const text = raw.trim();
  if (text === "true") return true;
  if (text === "false") return false;
  if (text === "{}") return {};
  if (text === "[]") return [];
  if ((text.startsWith('"') && text.endsWith('"')) || (text.startsWith("'") && text.endsWith("'"))) {
    return text.slice(1, -1);
  }
  if (/^-?\d[\d_]*$/.test(text)) return Number(text.replace(/_/g, ""));
  if (/^-?\d[\d_]*\.[\d_]+$/.test(text)) return Number(text.replace(/_/g, ""));
  return text;
}

function parseToml(text) {
  const rows = [];
  let current = null;
  let section = null;
  for (const rawLine of text.split(/\r?\n/)) {
    const line = rawLine.replace(/#.*$/, "").trim();
    if (!line) continue;
    if (line === "[[data]]") {
      current = {};
      rows.push(current);
      section = current;
      continue;
    }
    const table = line.match(/^\[data\.(.+)\]$/);
    if (table) {
      if (!current) continue;
      const parts = table[1].split(".").map((part) => part.replace(/^"|"$/g, ""));
      let cursor = current;
      for (const part of parts) {
        if (!cursor[part] || typeof cursor[part] !== "object") cursor[part] = {};
        cursor = cursor[part];
      }
      section = cursor;
      continue;
    }
    const pair = line.match(/^([A-Za-z0-9_."]+)\s*=\s*(.+)$/);
    if (!pair || !section) continue;
    const key = pair[1].replace(/^"|"$/g, "");
    section[key] = parseTomlValue(pair[2]);
  }
  return rows;
}

function readRows(filePath) {
  const text = fs.readFileSync(filePath, "utf8");
  const suffix = path.extname(filePath).toLowerCase();
  let loaded = [];
  if (suffix === ".yaml" || suffix === ".yml") {
    loaded = yaml.load(text) || [];
  } else if (suffix === ".json") {
    loaded = text.trim() ? JSON.parse(text) : [];
  } else if (suffix === ".toml") {
    loaded = parseToml(text);
  }
  if (loaded && !Array.isArray(loaded) && typeof loaded === "object") {
    loaded = loaded.data || loaded;
  }
  if (!Array.isArray(loaded)) return [];
  return loaded.filter((item) => {
    if (!item || typeof item !== "object") return false;
    if (item.$$indexCreated && item.ck_id == null && item.cv_name == null) return false;
    return true;
  });
}

function loadTable(directory, table) {
  for (const ext of [".yaml", ".yml", ".toml", ".json"]) {
    const filePath = path.join(directory, table + ext);
    if (fs.existsSync(filePath) && fs.statSync(filePath).isFile()) {
      return readRows(filePath);
    }
  }
  return [];
}

function loggerLevel(directory) {
  const filePath = path.join(directory, "logger.json");
  if (!fs.existsSync(filePath)) return "INFO";
  try {
    const data = JSON.parse(fs.readFileSync(filePath, "utf8"));
    const level = data && data.loggers && data.loggers.root && data.loggers.root.level;
    return level ? String(level) : "INFO";
  } catch (err) {
    return "INFO";
  }
}

class DataSources {
  constructor() {
    this.items = [];
    this.byId = new Map();
    this.names = new Set();
  }

  add(spec) {
    const ident = identity(spec);
    if (this.byId.has(ident)) {
      const name = this.byId.get(ident);
      const current = this.items.find((item) => item.name === name);
      mergePool(current, spec);
      return name;
    }
    const name = uniqueName(spec.hint || "db", this.names);
    this.names.add(name);
    this.byId.set(ident, name);
    const item = {name, type: spec.type};
    if (spec.type === "oracle") {
      item.connectString = spec.connectString;
      if (spec.username) item.user = spec.username;
    } else {
      item.url = spec.url;
      if (spec.username) item.username = spec.username;
    }
    if (spec.password != null && spec.password !== "") item.password = spec.password;
    if (spec.schema) item.schema = spec.schema;
    const [poolMax, poolMin] = poolKeys(spec.type);
    if (spec.maxPool != null) item[poolMax] = spec.maxPool;
    if (spec.minPool != null) item[poolMin] = spec.minPool;
    const timeout = queryTimeoutValue(spec.queryTimeout);
    if (timeout != null) item.queryTimeout = timeout;
    this.items.push(item);
    return name;
  }
}

function identity(spec) {
  if (spec.type === "oracle") {
    return ["oracle", spec.connectString || "", spec.username || "", spec.password || ""].join("\0");
  }
  return ["postgresql", spec.url || "", spec.username || "", spec.password || "", spec.schema || ""].join("\0");
}

function poolKeys(dbType) {
  return dbType === "oracle" ? ["poolMax", "poolMin"] : ["maxPool", "minPool"];
}

const DURATION_UNITS = {
  ns: 1e-9,
  us: 1e-6,
  "µs": 1e-6,
  "μs": 1e-6,
  ms: 1e-3,
  s: 1,
  m: 60,
  h: 3600,
};
const DURATION_PART = /^(\d+(?:\.\d+)?)(ns|us|µs|μs|ms|s|m|h)/;

function queryTimeoutSeconds(value) {
  if (typeof value === "boolean" || value == null) return null;
  if (typeof value === "number" && Number.isFinite(value)) return value;
  const text = String(value).trim();
  if (!text) return null;
  if (/^[+-]?\d+(\.\d+)?$/.test(text)) return Number(text);
  const sign = text.startsWith("-") ? -1 : 1;
  let rest = text[0] === "+" || text[0] === "-" ? text.slice(1) : text;
  if (!rest) return null;
  let total = 0;
  let matched = false;
  while (rest) {
    const match = DURATION_PART.exec(rest);
    if (!match) return null;
    matched = true;
    total += Number(match[1]) * DURATION_UNITS[match[2]];
    rest = rest.slice(match[0].length);
  }
  return matched ? sign * total : null;
}

function queryTimeoutValue(value) {
  if (value == null || value === "") return null;
  if (typeof value === "string" && !value.trim()) return null;
  return value;
}

function mergeQueryTimeout(current, incoming) {
  incoming = queryTimeoutValue(incoming);
  if (incoming == null) return queryTimeoutValue(current);
  current = queryTimeoutValue(current);
  if (current == null) return incoming;
  const left = queryTimeoutSeconds(current);
  const right = queryTimeoutSeconds(incoming);
  if (left == null) return right != null ? incoming : current;
  if (right == null) return current;
  return right > left ? incoming : current;
}

function mergePool(current, spec) {
  const [poolMax, poolMin] = poolKeys(current.type || spec.type);
  if (spec.maxPool != null) {
    current[poolMax] = Math.max(Number(current[poolMax] || 0), Number(spec.maxPool));
  }
  if (spec.minPool != null) {
    current[poolMin] = current[poolMin] == null ? Number(spec.minPool) : Math.min(Number(current[poolMin]), Number(spec.minPool));
  }
  const timeout = mergeQueryTimeout(current.queryTimeout, spec.queryTimeout);
  if (timeout == null) delete current.queryTimeout;
  else current.queryTimeout = timeout;
}

function uniqueName(hint, used) {
  const base = String(hint).replace(/[^A-Za-z0-9_]+/g, "_").replace(/^_+|_+$/g, "") || "db";
  let name = base;
  let index = 2;
  while (used.has(name)) {
    name = `${base}_${index}`;
    index += 1;
  }
  return name;
}

function pluginIsOracle(pluginName, rawPlugin, connect) {
  const blob = `${pluginName} ${rawPlugin} ${connect}`.toLowerCase();
  return blob.includes("oracle") || String(connect).toLowerCase().startsWith("oracle:");
}

function parseConnect(connect, params, oracle) {
  const username = params.username != null ? params.username : params.user;
  const password = params.password;
  const schema = params.schema != null ? params.schema : params.currentSchema;
  const spec = {
    username: username == null ? "" : String(username),
    password: password == null ? "" : String(password),
    schema: schema == null ? "" : String(schema),
    maxPool: params.poolMax != null ? params.poolMax : params.maxPool,
    minPool: params.poolMin != null ? params.poolMin : params.minPool,
    queryTimeout: params.queryTimeout,
  };
  const match = CONNECT_RE.exec(String(connect).trim());
  if (oracle || (match && match.groups.scheme.toLowerCase() === "oracle")) {
    spec.type = "oracle";
    spec.connectString = String(connect).trim();
    if (match) {
      if (match.groups.user && !spec.username) spec.username = decodeURIComponent(match.groups.user);
      if (match.groups.password != null && spec.password === "") spec.password = decodeURIComponent(match.groups.password);
      spec.hint = match.groups.db || match.groups.host || "oracle";
    } else {
      spec.hint = "oracle";
    }
    return spec;
  }
  spec.type = "postgresql";
  if (match) {
    if (match.groups.user && !spec.username) spec.username = decodeURIComponent(match.groups.user);
    if (match.groups.password != null && spec.password === "") spec.password = decodeURIComponent(match.groups.password);
    const host = match.groups.host;
    const database = match.groups.db || "";
    let url = `postgres://${host}/${database}`;
    if (match.groups.query) url += `?${match.groups.query}`;
    spec.url = url;
    spec.hint = database || "db";
    return spec;
  }
  spec.url = String(connect).trim();
  spec.hint = "db";
  return spec;
}

function typeormConnect(store) {
  const host = store.host;
  const database = store.database;
  if (!host || !database) return null;
  const port = store.port || 5432;
  const dbType = String(store.type || "postgres").toLowerCase();
  const username = store.username || store.user || "";
  const password = store.password || "";
  if (dbType.includes("oracle")) {
    return {
      type: "oracle",
      connectString: `${host}:${port}/${database}`,
      username: String(username),
      password: String(password),
      hint: String(database),
    };
  }
  return {
    type: "postgresql",
    url: `postgres://${host}:${port}/${database}`,
    username: String(username),
    password: String(password),
    schema: String(store.schema || ""),
    hint: String(database),
  };
}

function extractDb(params, pluginName, rawPlugin, sources) {
  const connect = params.connectString;
  if (!connect) return params;
  const spec = parseConnect(String(connect), params, pluginIsOracle(pluginName, rawPlugin, String(connect)));
  const name = sources.add(spec);
  const cleaned = {};
  for (const [key, value] of Object.entries(params)) {
    if (!DB_KEYS.has(key)) cleaned[key] = value;
  }
  cleaned.db = {dataSource: name};
  return cleaned;
}

function convertUsers(value) {
  let rows = value;
  if (typeof value === "string") {
    const text = value.trim();
    if (!text) return [];
    try {
      rows = JSON.parse(text);
    } catch (err) {
      return value;
    }
  }
  if (!Array.isArray(rows)) return value;
  return rows.map((row) => {
    if (!row || typeof row !== "object") return row;
    const item = {};
    for (const [key, field] of Object.entries(row)) {
      item[USER_KEYS[String(key)] || stripKey(String(key))] = field;
    }
    return item;
  });
}

function convertMockAuth(params) {
  if (Object.prototype.hasOwnProperty.call(params, "users")) {
    const next = {...params};
    next.users = convertUsers(next.users);
    return next;
  }
  const users = [];
  if (params.adminUser) {
    users.push({
      id: "1",
      login: params.adminUser,
      password: params.adminPassword || "",
      actions: AUTHMOCK_ADMIN_ACTIONS,
    });
  }
  if (params.viewUser) {
    users.push({
      id: "2",
      login: params.viewUser,
      password: params.viewUser,
      actions: AUTHMOCK_VIEW_ACTIONS,
    });
  }
  if (!users.length) return params;
  const cleaned = {};
  for (const [key, value] of Object.entries(params)) {
    if (key !== "adminUser" && key !== "adminPassword" && key !== "viewUser") cleaned[key] = value;
  }
  cleaned.users = users;
  return cleaned;
}

function minutesDuration(value) {
  if (typeof value === "boolean" || value == null) return value;
  if (typeof value === "number" && Number.isFinite(value)) return `${value}m`;
  if (typeof value === "string" && /^\d+(\.\d+)?$/.test(value.trim())) return `${value.trim()}m`;
  return value;
}

function pairMap(value) {
  if (value && typeof value === "object" && !Array.isArray(value)) {
    const out = {};
    for (const [key, item] of Object.entries(value)) out[key] = item == null ? "" : String(item);
    return out;
  }
  if (!Array.isArray(value)) return null;
  const out = {};
  for (const row of value) {
    if (row && typeof row === "object" && row.key != null && row.key !== "") {
      out[String(row.key)] = row.value == null ? "" : String(row.value);
    }
  }
  return out;
}

function convertRestTransform(params) {
  const next = {...params};
  for (const [key, encrypt] of [["extraParam", "extraParamEncrypt"], ["extraHeaderIn", "extraHeaderInEncrypt"]]) {
    if (!Object.prototype.hasOwnProperty.call(next, key) && !Object.prototype.hasOwnProperty.call(next, encrypt)) continue;
    const merged = {};
    for (const src of [key, encrypt]) {
      const mapped = pairMap(next[src]);
      if (mapped) Object.assign(merged, mapped);
    }
    next[key] = merged;
    delete next[encrypt];
  }
  if (Array.isArray(next.defaultIncludeHeader)) {
    next.defaultIncludeHeader = next.defaultIncludeHeader
      .map((row) => (row && typeof row === "object" ? row.key : row))
      .filter((name) => name != null && name !== "")
      .map(String)
      .join(",");
  }
  return next;
}

function convertHttpsAgent(params) {
  if (!Object.prototype.hasOwnProperty.call(params, "httpsAgent")) return params;
  if (params.httpsAgent && typeof params.httpsAgent === "object" && !Array.isArray(params.httpsAgent)) {
    return {...params, httpsAgent: JSON.stringify(params.httpsAgent)};
  }
  return params;
}

function convertRedis(params) {
  if (params.url || !params.host) return params;
  return {...params, url: `redis://${params.host}:${params.port || 6379}`};
}

function convertUserInfoMap(params) {
  const rows = params.mapKeyCloakUserInfo;
  if (!Array.isArray(rows)) return params;
  params.mapKeyCloakUserInfo = rows.map((row) => {
    if (!row || typeof row !== "object" || Array.isArray(row)) return row;
    const item = {...row};
    if (item.inKey == null && Object.prototype.hasOwnProperty.call(item, "in")) {
      item.inKey = item.in;
      delete item.in;
    }
    if (item.outKey == null && Object.prototype.hasOwnProperty.call(item, "out")) {
      item.outKey = item.out;
      delete item.out;
    }
    return item;
  });
  return params;
}

function helmetConfig(raw) {
  if (raw && typeof raw === "object" && !Array.isArray(raw)) return raw;
  if (typeof raw === "string" && raw.trim()) {
    try {
      const parsed = JSON.parse(raw);
      if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) return parsed;
    } catch (err) {
      return {};
    }
  }
  return {};
}

function convertParameter(raw, pluginName, rawPlugin, sources) {
  let params = renameTree(parseParams(raw));
  delete params.defaultUseMacros;
  if (Object.prototype.hasOwnProperty.call(params, "lvl_logger")) {
    if (!Object.prototype.hasOwnProperty.call(params, "lvlLogger")) params.lvlLogger = params.lvl_logger;
    delete params.lvl_logger;
  }
  if (pluginName === "mock_auth") params = convertMockAuth(params);
  if (pluginName === "mock_auth" && params.users != null) params.users = convertUsers(params.users);
  if (pluginName === "essence" && Object.prototype.hasOwnProperty.call(params, "disableCache")) {
    params.enableCache = !asBool(params.disableCache);
    delete params.disableCache;
  }
  if (pluginName === "keycloak_auth") params = convertUserInfoMap(params);
  if (pluginName === "rest_transform_proxy") params = convertRestTransform(params);
  if (pluginName === "redis") params = convertRedis(params);
  params = convertHttpsAgent(params);
  if (rawPlugin && TOKEN_BEARER_PLUGINS.has(String(rawPlugin).toLowerCase())) {
    params.isTokenBearer = true;
  }
  if (DURATION_PLUGINS.has(pluginName) && Object.prototype.hasOwnProperty.call(params, "sessionDuration")) {
    params.sessionDuration = minutesDuration(params.sessionDuration);
  }
  if (DB_PLUGINS.has(pluginName) || params.connectString) {
    params = extractDb(params, pluginName, rawPlugin, sources);
  }
  return params;
}

function cookieFromSession(session) {
  const cookie = session.cookie;
  const out = {};
  if (cookie && typeof cookie === "object") {
    for (const key of ["name", "path", "domain", "maxAge", "secure", "httpOnly", "sameSite", "partitioned"]) {
      if (Object.prototype.hasOwnProperty.call(cookie, key)) out[key] = cookie[key];
    }
  }
  if (out.name == null && session.name) out.name = session.name;
  return out;
}

function sessionStore(params, sources) {
  const session = params.paramSession;
  if (!session || typeof session !== "object") return null;
  const store = {};
  const cookie = cookieFromSession(session);
  if (Object.keys(cookie).length) store.cookie = cookie;
  const typeStore = String(session.typeStore || "").toLowerCase();
  if (typeStore === "typeorm" && session.typeorm && typeof session.typeorm === "object") {
    const spec = typeormConnect(session.typeorm);
    if (spec) {
      store.plugin = "database";
      store.db = {dataSource: sources.add(spec)};
    }
  }
  return Object.keys(store).length ? store : null;
}

function convertContext(row, sources) {
  const rawPlugin = row.ck_d_plugin;
  const pluginName = mapPlugin(rawPlugin);
  const params = convertParameter(row.cct_params, pluginName, String(rawPlugin || ""), sources);
  const item = {
    name: row.ck_id,
    path: row.cv_path,
    plugin: pluginName,
  };
  const store = sessionStore(params, sources);
  delete params.paramSession;
  delete params.attachmentType;
  if (store) item.sessionStore = store;
  for (const key of ["maxFileSize", "maxLogParamLen", "maxPostSize", "lvlLogger"]) {
    if (Object.prototype.hasOwnProperty.call(params, key)) {
      item[key] = params[key];
      delete params[key];
    }
  }
  if (Object.prototype.hasOwnProperty.call(params, "enableCors")) {
    item.enableCors = params.enableCors;
    delete params.enableCors;
  }
  if (Object.prototype.hasOwnProperty.call(params, "cors")) {
    item.cors = params.cors;
    delete params.cors;
  }
  if (Object.prototype.hasOwnProperty.call(params, "enableHelmet")) {
    item.enableHelmet = params.enableHelmet;
    delete params.enableHelmet;
  }
  if (Object.prototype.hasOwnProperty.call(params, "helmet") || Object.prototype.hasOwnProperty.call(item, "enableHelmet")) {
    item.helmet = helmetConfig(params.helmet);
    delete params.helmet;
  }
  item.parameter = params;
  return item;
}

function convertProvider(row, sources) {
  const rawPlugin = row.ck_d_plugin;
  const pluginName = mapPlugin(rawPlugin);
  const item = {
    name: row.ck_id,
    plugin: pluginName,
  };
  if (row.ck_context) item.context = row.ck_context;
  if (Object.prototype.hasOwnProperty.call(row, "cl_autoload") && !asBool(row.cl_autoload)) item.disable = true;
  const params = convertParameter(row.cct_params, pluginName, String(rawPlugin || ""), sources);
  for (const key of ["defaultNeedSession", "defaultType", "needSession", "type", "useMacros"]) {
    delete params[key];
  }
  item.parameter = params;
  return item;
}

function convertData(row, sources) {
  const rawPlugin = row.ck_d_plugin;
  const pluginName = mapPlugin(rawPlugin);
  const item = {
    name: row.cv_name || row.ck_id,
    plugin: pluginName,
  };
  if (row.ck_context) item.context = row.ck_context;
  if (row.ck_d_provider) item.provider = row.ck_d_provider;
  if (Object.prototype.hasOwnProperty.call(row, "cl_required")) item.require = asBool(row.cl_required);
  if (Object.prototype.hasOwnProperty.call(row, "cl_default")) item.default = asBool(row.cl_default);
  if (row.cn_order != null) item.order = row.cn_order;
  item.parameter = convertParameter(row.cct_params, pluginName, String(rawPlugin || ""), sources);
  return item;
}

function convertEvent(row, sources) {
  const rawPlugin = row.ck_d_plugin;
  const pluginName = mapPlugin(rawPlugin);
  return {
    name: row.ck_id,
    plugin: pluginName,
    parameter: convertParameter(row.cct_params, pluginName, String(rawPlugin || ""), sources),
  };
}

const SHEDLOCK_KEYS = ["table", "idField", "hostField", "dateField", "lockInterval"];

function lockInterval(value) {
  if (typeof value === "boolean" || value == null) return value;
  if (typeof value === "number" && Number.isFinite(value)) return `${value}s`;
  const text = String(value).trim();
  if (/^\d+(\.\d+)?$/.test(text)) return `${text}s`;
  return text;
}

function shedlockBlock(raw, sources, pluginName, rawPlugin) {
  if (raw == null || raw === "") return null;
  if (typeof raw === "string") {
    const text = raw.trim();
    if (!text) return null;
    try {
      raw = JSON.parse(text);
    } catch (err) {
      warn("shedlock не JSON, секция пропущена");
      return null;
    }
  }
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return null;
  const block = renameTree(raw);
  const out = {};
  const db = block.db;
  let connect = null;
  let specParams = block;
  if (db && typeof db === "object" && !Array.isArray(db)) {
    connect = db.connectString;
    specParams = db;
    if (db.dataSource) out.db = {dataSource: db.dataSource};
  } else if (typeof db === "string" && db.trim()) {
    out.db = {dataSource: db.trim()};
  }
  if (!connect) connect = block.connectString;
  if (connect && !out.db) {
    const spec = parseConnect(String(connect), specParams, pluginIsOracle(pluginName, rawPlugin, String(connect)));
    out.db = {dataSource: sources.add(spec)};
  }
  for (const key of SHEDLOCK_KEYS) {
    if (block[key] == null || block[key] === "") continue;
    out[key] = key === "lockInterval" ? lockInterval(block[key]) : block[key];
  }
  return Object.keys(out).length ? out : null;
}

function convertScheduler(row, sources) {
  const rawPlugin = row.ck_d_plugin;
  const pluginName = mapPlugin(rawPlugin);
  const item = {
    name: row.ck_id,
    plugin: pluginName,
    enable: asBool(row.cl_enable == null ? true : row.cl_enable),
  };
  if (row.cv_cron) item.cron = row.cv_cron;
  const params = convertParameter(row.cct_params, pluginName, String(rawPlugin || ""), sources);
  let rawLock = row.shedlock != null ? row.shedlock : row.cct_shedlock;
  if (rawLock == null || rawLock === "") rawLock = params.shedlock;
  delete params.shedlock;
  const lock = shedlockBlock(rawLock, sources, pluginName, String(rawPlugin || ""));
  if (lock) item.shedlock = lock;
  item.parameter = params;
  return item;
}

function convertServer(row) {
  const item = {name: row.ck_id};
  if (row.cv_ip) item.addr = row.cv_ip;
  if (row.cn_port != null) item.port = row.cn_port;
  return item;
}

function fillProbe(contexts, sources) {
  const names = sources.items.map((item) => item.name);
  if (!names.length) return;
  for (const item of contexts) {
    if (item.plugin !== "probe") continue;
    const params = item.parameter || (item.parameter = {});
    for (const key of ["readinessDataSource", "livenessDataSource", "startupDataSource"]) {
      if (!params[key]) params[key] = names.slice();
    }
  }
}

function convertDir(directory) {
  if (!fs.existsSync(directory) || !fs.statSync(directory).isDirectory()) {
    console.error(`нет каталога ${directory}`);
    process.exit(1);
  }
  const sources = new DataSources();
  const contexts = loadTable(directory, "t_context").map((row) => convertContext(row, sources));
  const providers = loadTable(directory, "t_providers").map((row) => convertProvider(row, sources));
  const data = loadTable(directory, "t_plugins").map((row) => convertData(row, sources));
  const events = loadTable(directory, "t_events").map((row) => convertEvent(row, sources));
  const schedulers = loadTable(directory, "t_schedulers").map((row) => convertScheduler(row, sources));
  const servers = loadTable(directory, "t_servers").map(convertServer);
  const queries = loadTable(directory, "t_query");
  if (queries.length) warn(`t_query: ${queries.length} записей пропущены, в application.yaml их нет`);
  fillProbe(contexts, sources);

  const plugin = {};
  if (contexts.length) plugin.context = contexts;
  if (providers.length) plugin.provider = providers;
  if (data.length) plugin.data = data;
  if (events.length) plugin.event = events;
  if (schedulers.length) plugin.scheduler = schedulers;

  const result = {server: {loggerLevel: loggerLevel(directory)}};
  if (sources.items.length) result.dataSource = sources.items;
  if (servers.length) result.cluster = {enable: false, servers};
  if (Object.keys(plugin).length) result.plugin = plugin;
  return result;
}

function yamlScalar(value) {
  if (value === true) return "true";
  if (value === false) return "false";
  if (value == null) return "null";
  if (typeof value === "number") return String(value);
  const text = String(value);
  if (text === "" || /[:#{}[\],&*?|<>=!%@`'"\\]/.test(text) || text.trim() !== text) {
    return JSON.stringify(text);
  }
  if (["true", "false", "null", "yes", "no", "on", "off"].includes(text.toLowerCase())) {
    return JSON.stringify(text);
  }
  if (/^-?\d+(\.\d+)?$/.test(text)) return JSON.stringify(text);
  return text;
}

function dumpYaml(value, indent = 0) {
  const pad = "  ".repeat(indent);
  if (value && typeof value === "object" && !Array.isArray(value)) {
    const keys = Object.keys(value);
    if (!keys.length) return [pad + "{}"];
    const lines = [];
    for (const key of keys) {
      const item = value[key];
      if (item && typeof item === "object") {
        const empty = Array.isArray(item) ? item.length === 0 : Object.keys(item).length === 0;
        if (empty) {
          lines.push(`${pad}${key}: ${Array.isArray(item) ? "[]" : "{}"}`);
        } else {
          lines.push(`${pad}${key}:`);
          lines.push(...dumpYaml(item, indent + 1));
        }
      } else {
        lines.push(`${pad}${key}: ${yamlScalar(item)}`);
      }
    }
    return lines;
  }
  if (Array.isArray(value)) {
    if (!value.length) return [pad + "[]"];
    const lines = [];
    for (const item of value) {
      if (item && typeof item === "object" && !Array.isArray(item)) {
        const nested = dumpYaml(item, indent + 1);
        nested.forEach((line, index) => {
          if (index === 0) lines.push(pad + "- " + line.slice((indent + 1) * 2));
          else lines.push(line);
        });
      } else if (Array.isArray(item)) {
        lines.push(pad + "-");
        lines.push(...dumpYaml(item, indent + 1));
      } else {
        lines.push(`${pad}- ${yamlScalar(item)}`);
      }
    }
    return lines;
  }
  return [pad + yamlScalar(value)];
}

function parseArgs(argv) {
  const args = {configDir: null, output: null};
  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === "-o" || arg === "--output") {
      args.output = argv[i + 1];
      i += 1;
    } else if (arg === "-h" || arg === "--help") {
      console.log("node scripts/node_config_to_application.js <каталог> [-o application.yaml]");
      process.exit(0);
    } else if (!args.configDir) {
      args.configDir = arg;
    }
  }
  if (!args.configDir) {
    console.error("укажите каталог со старыми конфигами");
    process.exit(1);
  }
  return args;
}

function main() {
  const args = parseArgs(process.argv.slice(2));
  const text = dumpYaml(convertDir(args.configDir)).join("\n") + "\n";
  if (args.output) fs.writeFileSync(args.output, text, "utf8");
  else process.stdout.write(text);
}

main();
