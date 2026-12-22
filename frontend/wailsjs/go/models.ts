export namespace main {
	
	export class ContainerTestResult {
	    success: boolean;
	    message: string;
	    logs?: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.logs = source["logs"];
	    }
	}
	export class Event {
	    source: string;
	    data: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new Event(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.data = source["data"];
	    }
	}
	export class SOCKS5ConfigResponse {
	    socks5_config?: models.SOCKS5Config;
	    domain_takeover?: models.DomainTakeoverConfig;
	
	    static createFrom(source: any = {}) {
	        return new SOCKS5ConfigResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.socks5_config = this.convertValues(source["socks5_config"], models.SOCKS5Config);
	        this.domain_takeover = this.convertValues(source["domain_takeover"], models.DomainTakeoverConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ScriptErrorLog {
	    // Go type: time
	    timestamp: any;
	    error: string;
	    response_id: string;
	    path: string;
	    method: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptErrorLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.error = source["error"];
	        this.response_id = source["response_id"];
	        this.path = source["path"];
	        this.method = source["method"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ServerStatus {
	    running: boolean;
	    port: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.port = source["port"];
	        this.error = source["error"];
	    }
	}

}

export namespace models {
	
	export class DNSOverride {
	    id: string;
	    pattern: string;
	    type: string;
	    target: string;
	    enabled: boolean;
	    priority: number;
	
	    static createFrom(source: any = {}) {
	        return new DNSOverride(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.pattern = source["pattern"];
	        this.type = source["type"];
	        this.target = source["target"];
	        this.enabled = source["enabled"];
	        this.priority = source["priority"];
	    }
	}
	export class DNSOverrideConfig {
	    enabled: boolean;
	    overrides: DNSOverride[];
	    upstream_servers?: string[];
	    use_system_dns: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DNSOverrideConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.overrides = this.convertValues(source["overrides"], DNSOverride);
	        this.upstream_servers = source["upstream_servers"];
	        this.use_system_dns = source["use_system_dns"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DomainConfig {
	    id: string;
	    pattern: string;
	    overlay_mode: boolean;
	    enabled: boolean;
	    connect_timeout_secs?: number;
	    total_timeout_secs?: number;
	
	    static createFrom(source: any = {}) {
	        return new DomainConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.pattern = source["pattern"];
	        this.overlay_mode = source["overlay_mode"];
	        this.enabled = source["enabled"];
	        this.connect_timeout_secs = source["connect_timeout_secs"];
	        this.total_timeout_secs = source["total_timeout_secs"];
	    }
	}
	export class DomainTakeoverConfig {
	    domains: DomainConfig[];
	
	    static createFrom(source: any = {}) {
	        return new DomainTakeoverConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domains = this.convertValues(source["domains"], DomainConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SOCKS5Config {
	    enabled: boolean;
	    port: number;
	    authentication: boolean;
	    username?: string;
	    password?: string;
	    track_requests: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SOCKS5Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.port = source["port"];
	        this.authentication = source["authentication"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.track_requests = source["track_requests"];
	    }
	}
	export class CORSHeader {
	    name: string;
	    expression: string;
	
	    static createFrom(source: any = {}) {
	        return new CORSHeader(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.expression = source["expression"];
	    }
	}
	export class CORSConfig {
	    enabled: boolean;
	    mode?: string;
	    header_expressions?: CORSHeader[];
	    script?: string;
	    options_default_status?: number;
	
	    static createFrom(source: any = {}) {
	        return new CORSConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.mode = source["mode"];
	        this.header_expressions = this.convertValues(source["header_expressions"], CORSHeader);
	        this.script = source["script"];
	        this.options_default_status = source["options_default_status"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CertPaths {
	    ca_cert_path?: string;
	    ca_key_path?: string;
	    server_cert_path?: string;
	    server_key_path?: string;
	    server_bundle_path?: string;
	
	    static createFrom(source: any = {}) {
	        return new CertPaths(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ca_cert_path = source["ca_cert_path"];
	        this.ca_key_path = source["ca_key_path"];
	        this.server_cert_path = source["server_cert_path"];
	        this.server_key_path = source["server_key_path"];
	        this.server_bundle_path = source["server_bundle_path"];
	    }
	}
	export class DevServerConfig {
	    project_dir: string;
	    command: string;
	    auto_install: boolean;
	    start_on_boot: boolean;
	    env_vars?: EnvironmentVar[];
	    proxy_config?: ProxyConfig;
	    node_version_manager?: string;
	    node_version?: string;
	    pre_run_script?: string;
	    cleanup_script?: string;
	
	    static createFrom(source: any = {}) {
	        return new DevServerConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project_dir = source["project_dir"];
	        this.command = source["command"];
	        this.auto_install = source["auto_install"];
	        this.start_on_boot = source["start_on_boot"];
	        this.env_vars = this.convertValues(source["env_vars"], EnvironmentVar);
	        this.proxy_config = this.convertValues(source["proxy_config"], ProxyConfig);
	        this.node_version_manager = source["node_version_manager"];
	        this.node_version = source["node_version"];
	        this.pre_run_script = source["pre_run_script"];
	        this.cleanup_script = source["cleanup_script"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FileServerConfig {
	    base_path: string;
	    enable_ssi: boolean;
	    spa_fallback: boolean;
	    spa_fallback_file?: string;
	    proxy_config?: ProxyConfig;
	
	    static createFrom(source: any = {}) {
	        return new FileServerConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.base_path = source["base_path"];
	        this.enable_ssi = source["enable_ssi"];
	        this.spa_fallback = source["spa_fallback"];
	        this.spa_fallback_file = source["spa_fallback_file"];
	        this.proxy_config = this.convertValues(source["proxy_config"], ProxyConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EnvironmentVar {
	    name: string;
	    value?: string;
	    expression?: string;
	
	    static createFrom(source: any = {}) {
	        return new EnvironmentVar(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	        this.expression = source["expression"];
	    }
	}
	export class VolumeMapping {
	    host_path: string;
	    container_path: string;
	    read_only: boolean;
	
	    static createFrom(source: any = {}) {
	        return new VolumeMapping(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host_path = source["host_path"];
	        this.container_path = source["container_path"];
	        this.read_only = source["read_only"];
	    }
	}
	export class ContainerConfig {
	    proxy_config: ProxyConfig;
	    image_name: string;
	    container_port: number;
	    exposed_ports?: string[];
	    pull_on_startup: boolean;
	    restart_policy?: string;
	    volumes?: VolumeMapping[];
	    environment?: EnvironmentVar[];
	    host_networking?: boolean;
	    docker_socket_access?: boolean;
	    restart_on_server_start?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ContainerConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proxy_config = this.convertValues(source["proxy_config"], ProxyConfig);
	        this.image_name = source["image_name"];
	        this.container_port = source["container_port"];
	        this.exposed_ports = source["exposed_ports"];
	        this.pull_on_startup = source["pull_on_startup"];
	        this.restart_policy = source["restart_policy"];
	        this.volumes = this.convertValues(source["volumes"], VolumeMapping);
	        this.environment = this.convertValues(source["environment"], EnvironmentVar);
	        this.host_networking = source["host_networking"];
	        this.docker_socket_access = source["docker_socket_access"];
	        this.restart_on_server_start = source["restart_on_server_start"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StatusTranslation {
	    from_pattern: string;
	    to_code: number;
	
	    static createFrom(source: any = {}) {
	        return new StatusTranslation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from_pattern = source["from_pattern"];
	        this.to_code = source["to_code"];
	    }
	}
	export class HeaderManipulation {
	    name: string;
	    mode: string;
	    value?: string;
	    expression?: string;
	
	    static createFrom(source: any = {}) {
	        return new HeaderManipulation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.mode = source["mode"];
	        this.value = source["value"];
	        this.expression = source["expression"];
	    }
	}
	export class ProxyConfig {
	    backend_url: string;
	    connect_timeout_seconds?: number;
	    timeout_seconds: number;
	    inbound_headers?: HeaderManipulation[];
	    outbound_headers?: HeaderManipulation[];
	    status_passthrough: boolean;
	    status_translation?: StatusTranslation[];
	    request_body_transform?: string;
	    body_transform?: string;
	    health_check_enabled: boolean;
	    health_check_interval: number;
	    health_check_path?: string;
	    csp?: CSPConfig;
	
	    static createFrom(source: any = {}) {
	        return new ProxyConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.backend_url = source["backend_url"];
	        this.connect_timeout_seconds = source["connect_timeout_seconds"];
	        this.timeout_seconds = source["timeout_seconds"];
	        this.inbound_headers = this.convertValues(source["inbound_headers"], HeaderManipulation);
	        this.outbound_headers = this.convertValues(source["outbound_headers"], HeaderManipulation);
	        this.status_passthrough = source["status_passthrough"];
	        this.status_translation = this.convertValues(source["status_translation"], StatusTranslation);
	        this.request_body_transform = source["request_body_transform"];
	        this.body_transform = source["body_transform"];
	        this.health_check_enabled = source["health_check_enabled"];
	        this.health_check_interval = source["health_check_interval"];
	        this.health_check_path = source["health_check_path"];
	        this.csp = this.convertValues(source["csp"], CSPConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DomainFilter {
	    mode: string;
	    patterns?: string[];
	
	    static createFrom(source: any = {}) {
	        return new DomainFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.patterns = source["patterns"];
	    }
	}
	export class TranslationRule {
	    pattern: string;
	    replace: string;
	
	    static createFrom(source: any = {}) {
	        return new TranslationRule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pattern = source["pattern"];
	        this.replace = source["replace"];
	    }
	}
	export class Endpoint {
	    id: string;
	    name: string;
	    path_prefix: string;
	    translation_mode: string;
	    translate_pattern?: string;
	    translate_replace?: string;
	    translation_rules?: TranslationRule[];
	    enabled?: boolean;
	    is_system?: boolean;
	    display_order?: number;
	    domain_filter?: DomainFilter;
	    type: string;
	    items?: ResponseItem[];
	    proxy_config?: ProxyConfig;
	    container_config?: ContainerConfig;
	    file_server_config?: FileServerConfig;
	    dev_server_config?: DevServerConfig;
	
	    static createFrom(source: any = {}) {
	        return new Endpoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.path_prefix = source["path_prefix"];
	        this.translation_mode = source["translation_mode"];
	        this.translate_pattern = source["translate_pattern"];
	        this.translate_replace = source["translate_replace"];
	        this.translation_rules = this.convertValues(source["translation_rules"], TranslationRule);
	        this.enabled = source["enabled"];
	        this.is_system = source["is_system"];
	        this.display_order = source["display_order"];
	        this.domain_filter = this.convertValues(source["domain_filter"], DomainFilter);
	        this.type = source["type"];
	        this.items = this.convertValues(source["items"], ResponseItem);
	        this.proxy_config = this.convertValues(source["proxy_config"], ProxyConfig);
	        this.container_config = this.convertValues(source["container_config"], ContainerConfig);
	        this.file_server_config = this.convertValues(source["file_server_config"], FileServerConfig);
	        this.dev_server_config = this.convertValues(source["dev_server_config"], DevServerConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ResponseGroup {
	    id?: string;
	    name: string;
	    expanded?: boolean;
	    enabled?: boolean;
	    use_global_cors?: boolean;
	    responses?: MethodResponse[];
	
	    static createFrom(source: any = {}) {
	        return new ResponseGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.expanded = source["expanded"];
	        this.enabled = source["enabled"];
	        this.use_global_cors = source["use_global_cors"];
	        this.responses = this.convertValues(source["responses"], MethodResponse);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ResponseItem {
	    type: string;
	    response?: MethodResponse;
	    group?: ResponseGroup;
	
	    static createFrom(source: any = {}) {
	        return new ResponseItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.response = this.convertValues(source["response"], MethodResponse);
	        this.group = this.convertValues(source["group"], ResponseGroup);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CSPDirective {
	    name: string;
	    sources: string[];
	
	    static createFrom(source: any = {}) {
	        return new CSPDirective(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.sources = source["sources"];
	    }
	}
	export class CSPConfig {
	    enabled: boolean;
	    directives?: CSPDirective[];
	
	    static createFrom(source: any = {}) {
	        return new CSPConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.directives = this.convertValues(source["directives"], CSPDirective);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HeaderValidation {
	    name: string;
	    mode?: string;
	    value?: string;
	    pattern?: string;
	    expression?: string;
	    required?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HeaderValidation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.mode = source["mode"];
	        this.value = source["value"];
	        this.pattern = source["pattern"];
	        this.expression = source["expression"];
	        this.required = source["required"];
	    }
	}
	export class RequestValidation {
	    mode?: string;
	    pattern?: string;
	    match_type?: string;
	    script?: string;
	    headers?: HeaderValidation[];
	
	    static createFrom(source: any = {}) {
	        return new RequestValidation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.pattern = source["pattern"];
	        this.match_type = source["match_type"];
	        this.script = source["script"];
	        this.headers = this.convertValues(source["headers"], HeaderValidation);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MethodResponse {
	    id?: string;
	    enabled?: boolean;
	    path_pattern: string;
	    methods: string[];
	    status_code: number;
	    status_text?: string;
	    headers?: Record<string, string>;
	    body?: string;
	    response_delay?: number;
	    response_mode?: string;
	    script_body?: string;
	    request_validation?: RequestValidation;
	    use_global_cors?: boolean;
	    csp?: CSPConfig;
	
	    static createFrom(source: any = {}) {
	        return new MethodResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.enabled = source["enabled"];
	        this.path_pattern = source["path_pattern"];
	        this.methods = source["methods"];
	        this.status_code = source["status_code"];
	        this.status_text = source["status_text"];
	        this.headers = source["headers"];
	        this.body = source["body"];
	        this.response_delay = source["response_delay"];
	        this.response_mode = source["response_mode"];
	        this.script_body = source["script_body"];
	        this.request_validation = this.convertValues(source["request_validation"], RequestValidation);
	        this.use_global_cors = source["use_global_cors"];
	        this.csp = this.convertValues(source["csp"], CSPConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AppConfig {
	    server_mode?: string;
	    port: number;
	    responses?: MethodResponse[];
	    items?: ResponseItem[];
	    endpoints?: Endpoint[];
	    // Go type: time
	    last_modified?: any;
	    http2_enabled?: boolean;
	    https_enabled?: boolean;
	    https_port?: number;
	    http_to_https_redirect?: boolean;
	    cert_mode?: string;
	    cert_paths?: CertPaths;
	    cert_names?: string[];
	    cors?: CORSConfig;
	    socks5_config?: SOCKS5Config;
	    domain_takeover?: DomainTakeoverConfig;
	    dns_overrides?: DNSOverrideConfig;
	    container_log_line_limit?: number;
	    ws_capture_bytes?: number;
	    selected_endpoint_id?: string;
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.server_mode = source["server_mode"];
	        this.port = source["port"];
	        this.responses = this.convertValues(source["responses"], MethodResponse);
	        this.items = this.convertValues(source["items"], ResponseItem);
	        this.endpoints = this.convertValues(source["endpoints"], Endpoint);
	        this.last_modified = this.convertValues(source["last_modified"], null);
	        this.http2_enabled = source["http2_enabled"];
	        this.https_enabled = source["https_enabled"];
	        this.https_port = source["https_port"];
	        this.http_to_https_redirect = source["http_to_https_redirect"];
	        this.cert_mode = source["cert_mode"];
	        this.cert_paths = this.convertValues(source["cert_paths"], CertPaths);
	        this.cert_names = source["cert_names"];
	        this.cors = this.convertValues(source["cors"], CORSConfig);
	        this.socks5_config = this.convertValues(source["socks5_config"], SOCKS5Config);
	        this.domain_takeover = this.convertValues(source["domain_takeover"], DomainTakeoverConfig);
	        this.dns_overrides = this.convertValues(source["dns_overrides"], DNSOverrideConfig);
	        this.container_log_line_limit = source["container_log_line_limit"];
	        this.ws_capture_bytes = source["ws_capture_bytes"];
	        this.selected_endpoint_id = source["selected_endpoint_id"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CACertInfo {
	    exists: boolean;
	    generated?: string;
	
	    static createFrom(source: any = {}) {
	        return new CACertInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exists = source["exists"];
	        this.generated = source["generated"];
	    }
	}
	
	
	
	
	
	
	export class ContainerStats {
	    endpoint_id: string;
	    cpu_percent: number;
	    memory_usage_mb: number;
	    memory_limit_mb: number;
	    memory_percent: number;
	    network_rx_bytes: number;
	    network_tx_bytes: number;
	    block_read_bytes: number;
	    block_write_bytes: number;
	    pids: number;
	    last_check: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.endpoint_id = source["endpoint_id"];
	        this.cpu_percent = source["cpu_percent"];
	        this.memory_usage_mb = source["memory_usage_mb"];
	        this.memory_limit_mb = source["memory_limit_mb"];
	        this.memory_percent = source["memory_percent"];
	        this.network_rx_bytes = source["network_rx_bytes"];
	        this.network_tx_bytes = source["network_tx_bytes"];
	        this.block_read_bytes = source["block_read_bytes"];
	        this.block_write_bytes = source["block_write_bytes"];
	        this.pids = source["pids"];
	        this.last_check = source["last_check"];
	    }
	}
	export class ContainerStatus {
	    endpoint_id: string;
	    container_id: string;
	    running: boolean;
	    status: string;
	    gone: boolean;
	    last_check: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.endpoint_id = source["endpoint_id"];
	        this.container_id = source["container_id"];
	        this.running = source["running"];
	        this.status = source["status"];
	        this.gone = source["gone"];
	        this.last_check = source["last_check"];
	    }
	}
	
	
	
	export class DevServerStatus {
	    endpoint_id: string;
	    running: boolean;
	    ready: boolean;
	    port: number;
	    process_id: number;
	    started_at?: string;
	    uptime_ms?: number;
	
	    static createFrom(source: any = {}) {
	        return new DevServerStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.endpoint_id = source["endpoint_id"];
	        this.running = source["running"];
	        this.ready = source["ready"];
	        this.port = source["port"];
	        this.process_id = source["process_id"];
	        this.started_at = source["started_at"];
	        this.uptime_ms = source["uptime_ms"];
	    }
	}
	export class DockerImageInfo {
	    image_name: string;
	    exposed_ports: string[];
	    volumes: string[];
	    environment: Record<string, string>;
	    working_dir?: string;
	    entrypoint?: string[];
	    cmd?: string[];
	    labels?: Record<string, string>;
	    suggested_health_check_path?: string;
	    is_http_service: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DockerImageInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image_name = source["image_name"];
	        this.exposed_ports = source["exposed_ports"];
	        this.volumes = source["volumes"];
	        this.environment = source["environment"];
	        this.working_dir = source["working_dir"];
	        this.entrypoint = source["entrypoint"];
	        this.cmd = source["cmd"];
	        this.labels = source["labels"];
	        this.suggested_health_check_path = source["suggested_health_check_path"];
	        this.is_http_service = source["is_http_service"];
	    }
	}
	
	
	
	
	
	
	
	
	export class HealthStatus {
	    endpoint_id: string;
	    healthy: boolean;
	    last_check: string;
	    error_message?: string;
	
	    static createFrom(source: any = {}) {
	        return new HealthStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.endpoint_id = source["endpoint_id"];
	        this.healthy = source["healthy"];
	        this.last_check = source["last_check"];
	        this.error_message = source["error_message"];
	    }
	}
	
	export class OverlaySimConfig {
	    mode: string;
	    timeout_secs?: number;
	    status_code?: number;
	
	    static createFrom(source: any = {}) {
	        return new OverlaySimConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.timeout_secs = source["timeout_secs"];
	        this.status_code = source["status_code"];
	    }
	}
	
	export class RecentFile {
	    path: string;
	    // Go type: time
	    last_accessed: any;
	    exists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RecentFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.last_accessed = this.convertValues(source["last_accessed"], null);
	        this.exists = source["exists"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SSEEvent {
	    id: string;
	    timestamp: string;
	    offset_ms: number;
	    event_type: string;
	    event_id?: string;
	    data: string;
	    data_size: number;
	    raw_text: string;
	    retry?: number;
	
	    static createFrom(source: any = {}) {
	        return new SSEEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.offset_ms = source["offset_ms"];
	        this.event_type = source["event_type"];
	        this.event_id = source["event_id"];
	        this.data = source["data"];
	        this.data_size = source["data_size"];
	        this.raw_text = source["raw_text"];
	        this.retry = source["retry"];
	    }
	}
	export class WebSocketEvent {
	    id: string;
	    timestamp: string;
	    offset_ms: number;
	    direction: string;
	    opcode: string;
	    data_size: number;
	    data_preview?: string;
	    close_code?: number;
	    close_text?: string;
	
	    static createFrom(source: any = {}) {
	        return new WebSocketEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.offset_ms = source["offset_ms"];
	        this.direction = source["direction"];
	        this.opcode = source["opcode"];
	        this.data_size = source["data_size"];
	        this.data_preview = source["data_preview"];
	        this.close_code = source["close_code"];
	        this.close_text = source["close_text"];
	    }
	}
	export class SOCKS5RequestInfo {
	    target_host: string;
	    target_port: number;
	    protocol: string;
	    is_intercepted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SOCKS5RequestInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.target_host = source["target_host"];
	        this.target_port = source["target_port"];
	        this.protocol = source["protocol"];
	        this.is_intercepted = source["is_intercepted"];
	    }
	}
	export class RequestLog {
	    id: string;
	    timestamp: string;
	    endpoint_id?: string;
	    response_id?: string;
	    validation_failed?: boolean;
	    response_failed?: boolean;
	    socks5_info?: SOCKS5RequestInfo;
	    is_websocket?: boolean;
	    websocket_events?: WebSocketEvent[];
	    ws_opened_at?: string;
	    ws_closed_at?: string;
	    ws_close_code?: number;
	    ws_close_reason?: string;
	    ws_frames_sent?: number;
	    ws_frames_recv?: number;
	    ws_bytes_total?: number;
	    is_sse?: boolean;
	    sse_events?: SSEEvent[];
	    sse_opened_at?: string;
	    sse_closed_at?: string;
	    sse_close_error?: string;
	    sse_event_count: number;
	    sse_bytes_total: number;
	    // Go type: struct { Method string "json:\"method\""; FullURL string "json:\"full_url\""; Path string "json:\"path\""; QueryParams map[string][]string "json:\"query_params,omitempty\""; Headers map[string][]string "json:\"headers,omitempty\""; Body string "json:\"body,omitempty\""; Protocol string "json:\"protocol,omitempty\""; SourceIP string "json:\"source_ip\""; UserAgent string "json:\"user_agent,omitempty\"" }
	    client_request: any;
	    // Go type: struct { StatusCode *int "json:\"status_code,omitempty\""; StatusText string "json:\"status_text,omitempty\""; Headers map[string][]string "json:\"headers,omitempty\""; Body string "json:\"body,omitempty\""; DelayMs *int64 "json:\"delay_ms,omitempty\""; RTTMs *int64 "json:\"rtt_ms,omitempty\"" }
	    client_response: any;
	    // Go type: struct { Method string "json:\"method\""; FullURL string "json:\"full_url\""; Path string "json:\"path\""; QueryParams map[string][]string "json:\"query_params,omitempty\""; Headers map[string][]string "json:\"headers,omitempty\""; Body string "json:\"body,omitempty\"" }
	    backend_request?: any;
	    // Go type: struct { StatusCode *int "json:\"status_code,omitempty\""; StatusText string "json:\"status_text,omitempty\""; Headers map[string][]string "json:\"headers,omitempty\""; Body string "json:\"body,omitempty\""; DelayMs *int64 "json:\"delay_ms,omitempty\""; RTTMs *int64 "json:\"rtt_ms,omitempty\"" }
	    backend_response?: any;
	
	    static createFrom(source: any = {}) {
	        return new RequestLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.endpoint_id = source["endpoint_id"];
	        this.response_id = source["response_id"];
	        this.validation_failed = source["validation_failed"];
	        this.response_failed = source["response_failed"];
	        this.socks5_info = this.convertValues(source["socks5_info"], SOCKS5RequestInfo);
	        this.is_websocket = source["is_websocket"];
	        this.websocket_events = this.convertValues(source["websocket_events"], WebSocketEvent);
	        this.ws_opened_at = source["ws_opened_at"];
	        this.ws_closed_at = source["ws_closed_at"];
	        this.ws_close_code = source["ws_close_code"];
	        this.ws_close_reason = source["ws_close_reason"];
	        this.ws_frames_sent = source["ws_frames_sent"];
	        this.ws_frames_recv = source["ws_frames_recv"];
	        this.ws_bytes_total = source["ws_bytes_total"];
	        this.is_sse = source["is_sse"];
	        this.sse_events = this.convertValues(source["sse_events"], SSEEvent);
	        this.sse_opened_at = source["sse_opened_at"];
	        this.sse_closed_at = source["sse_closed_at"];
	        this.sse_close_error = source["sse_close_error"];
	        this.sse_event_count = source["sse_event_count"];
	        this.sse_bytes_total = source["sse_bytes_total"];
	        this.client_request = this.convertValues(source["client_request"], Object);
	        this.client_response = this.convertValues(source["client_response"], Object);
	        this.backend_request = this.convertValues(source["backend_request"], Object);
	        this.backend_response = this.convertValues(source["backend_response"], Object);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RequestLogSummary {
	    id: string;
	    timestamp: string;
	    endpoint_id?: string;
	    response_id?: string;
	    method: string;
	    path: string;
	    source_ip: string;
	    client_status?: number;
	    backend_status?: number;
	    client_rtt?: number;
	    backend_rtt?: number;
	    has_backend: boolean;
	    client_body_size: number;
	    pending: boolean;
	    validation_failed?: boolean;
	    response_failed?: boolean;
	    target_host?: string;
	    target_port?: number;
	    is_websocket?: boolean;
	    ws_is_open: boolean;
	    ws_frames_sent?: number;
	    ws_frames_recv?: number;
	    ws_bytes_total?: number;
	    ws_close_code?: number;
	    ws_opened_at?: string;
	    ws_closed_at?: string;
	    is_sse?: boolean;
	    sse_is_open: boolean;
	    sse_event_count: number;
	    sse_bytes_total?: number;
	    sse_opened_at?: string;
	    sse_closed_at?: string;
	
	    static createFrom(source: any = {}) {
	        return new RequestLogSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.endpoint_id = source["endpoint_id"];
	        this.response_id = source["response_id"];
	        this.method = source["method"];
	        this.path = source["path"];
	        this.source_ip = source["source_ip"];
	        this.client_status = source["client_status"];
	        this.backend_status = source["backend_status"];
	        this.client_rtt = source["client_rtt"];
	        this.backend_rtt = source["backend_rtt"];
	        this.has_backend = source["has_backend"];
	        this.client_body_size = source["client_body_size"];
	        this.pending = source["pending"];
	        this.validation_failed = source["validation_failed"];
	        this.response_failed = source["response_failed"];
	        this.target_host = source["target_host"];
	        this.target_port = source["target_port"];
	        this.is_websocket = source["is_websocket"];
	        this.ws_is_open = source["ws_is_open"];
	        this.ws_frames_sent = source["ws_frames_sent"];
	        this.ws_frames_recv = source["ws_frames_recv"];
	        this.ws_bytes_total = source["ws_bytes_total"];
	        this.ws_close_code = source["ws_close_code"];
	        this.ws_opened_at = source["ws_opened_at"];
	        this.ws_closed_at = source["ws_closed_at"];
	        this.is_sse = source["is_sse"];
	        this.sse_is_open = source["sse_is_open"];
	        this.sse_event_count = source["sse_event_count"];
	        this.sse_bytes_total = source["sse_bytes_total"];
	        this.sse_opened_at = source["sse_opened_at"];
	        this.sse_closed_at = source["sse_closed_at"];
	    }
	}
	
	
	
	
	export class SOCKS5DomainInfo {
	    domain: string;
	    request_count: number;
	    first_seen: string;
	    last_seen: string;
	    is_configured: boolean;
	    is_intercepted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SOCKS5DomainInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domain = source["domain"];
	        this.request_count = source["request_count"];
	        this.first_seen = source["first_seen"];
	        this.last_seen = source["last_seen"];
	        this.is_configured = source["is_configured"];
	        this.is_intercepted = source["is_intercepted"];
	    }
	}
	
	
	export class ServerSettings {
	    server_mode?: string;
	    port?: number;
	    http2_enabled?: boolean;
	    https_enabled?: boolean;
	    https_port?: number;
	    http_to_https_redirect?: boolean;
	    cert_mode?: string;
	    cert_paths?: CertPaths;
	    cert_names?: string[];
	    cors?: CORSConfig;
	    socks5_config?: SOCKS5Config;
	    domain_takeover?: DomainTakeoverConfig;
	    ws_capture_bytes?: number;
	
	    static createFrom(source: any = {}) {
	        return new ServerSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.server_mode = source["server_mode"];
	        this.port = source["port"];
	        this.http2_enabled = source["http2_enabled"];
	        this.https_enabled = source["https_enabled"];
	        this.https_port = source["https_port"];
	        this.http_to_https_redirect = source["http_to_https_redirect"];
	        this.cert_mode = source["cert_mode"];
	        this.cert_paths = this.convertValues(source["cert_paths"], CertPaths);
	        this.cert_names = source["cert_names"];
	        this.cors = this.convertValues(source["cors"], CORSConfig);
	        this.socks5_config = this.convertValues(source["socks5_config"], SOCKS5Config);
	        this.domain_takeover = this.convertValues(source["domain_takeover"], DomainTakeoverConfig);
	        this.ws_capture_bytes = source["ws_capture_bytes"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	

}

export namespace server {
	
	export class ProjectInfo {
	    name: string;
	    scripts: Record<string, string>;
	    suggested_scripts: string[];
	    detected_framework: string;
	    package_manager: string;
	    has_node_modules: boolean;
	    error?: string;
	    nvm_available: boolean;
	    fnm_available: boolean;
	    volta_available: boolean;
	    nvmrc_version?: string;
	    node_version_file?: string;
	    volta_node_version?: string;
	    suggested_manager?: string;
	    suggested_version?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProjectInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.scripts = source["scripts"];
	        this.suggested_scripts = source["suggested_scripts"];
	        this.detected_framework = source["detected_framework"];
	        this.package_manager = source["package_manager"];
	        this.has_node_modules = source["has_node_modules"];
	        this.error = source["error"];
	        this.nvm_available = source["nvm_available"];
	        this.fnm_available = source["fnm_available"];
	        this.volta_available = source["volta_available"];
	        this.nvmrc_version = source["nvmrc_version"];
	        this.node_version_file = source["node_version_file"];
	        this.volta_node_version = source["volta_node_version"];
	        this.suggested_manager = source["suggested_manager"];
	        this.suggested_version = source["suggested_version"];
	    }
	}

}

