export namespace wailsapi {
	
	export class WorkspacePageResponse {
	    items: workspace.WorkspaceListItem[];
	    total: number;
	    page: number;
	    pageSize: number;
	    totalPages: number;
	    hasPrevious: boolean;
	    hasNext: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WorkspacePageResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], workspace.WorkspaceListItem);
	        this.total = source["total"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.totalPages = source["totalPages"];
	        this.hasPrevious = source["hasPrevious"];
	        this.hasNext = source["hasNext"];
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

export namespace workspace {
	
	export class AIConfigReference {
	    configId: string;
	    provider: string;
	    model: string;
	    summaryPromptTemplateId: string;
	    dailyPromptTemplateId: string;
	    weeklyPromptTemplateId: string;
	    temperature: number;
	    maxTokens: number;
	
	    static createFrom(source: any = {}) {
	        return new AIConfigReference(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configId = source["configId"];
	        this.provider = source["provider"];
	        this.model = source["model"];
	        this.summaryPromptTemplateId = source["summaryPromptTemplateId"];
	        this.dailyPromptTemplateId = source["dailyPromptTemplateId"];
	        this.weeklyPromptTemplateId = source["weeklyPromptTemplateId"];
	        this.temperature = source["temperature"];
	        this.maxTokens = source["maxTokens"];
	    }
	}
	export class DailyReportConfig {
	    enabled: boolean;
	    generateMode: string;
	    generateTime: string;
	    generateEmptyReport: boolean;
	    includeFileChanges: boolean;
	    includeGitCommits: boolean;
	    includeBranchChanges: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DailyReportConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.generateMode = source["generateMode"];
	        this.generateTime = source["generateTime"];
	        this.generateEmptyReport = source["generateEmptyReport"];
	        this.includeFileChanges = source["includeFileChanges"];
	        this.includeGitCommits = source["includeGitCommits"];
	        this.includeBranchChanges = source["includeBranchChanges"];
	    }
	}
	export class WeeklyReportConfig {
	    enabled: boolean;
	    generateMode: string;
	    generateWeekday: number;
	    generateTime: string;
	    weekStart: number;
	    includeDailyReports: boolean;
	    includeUnreportedChanges: boolean;
	    generateEmptyReport: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WeeklyReportConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.generateMode = source["generateMode"];
	        this.generateWeekday = source["generateWeekday"];
	        this.generateTime = source["generateTime"];
	        this.weekStart = source["weekStart"];
	        this.includeDailyReports = source["includeDailyReports"];
	        this.includeUnreportedChanges = source["includeUnreportedChanges"];
	        this.generateEmptyReport = source["generateEmptyReport"];
	    }
	}
	export class ReportConfig {
	    generateSegmentSummary: boolean;
	    minChangeInterval: number;
	    dailyReport: DailyReportConfig;
	    weeklyReport: WeeklyReportConfig;
	    outputDirectory: string;
	    outputFormats: string[];
	    retentionDays: number;
	
	    static createFrom(source: any = {}) {
	        return new ReportConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.generateSegmentSummary = source["generateSegmentSummary"];
	        this.minChangeInterval = source["minChangeInterval"];
	        this.dailyReport = this.convertValues(source["dailyReport"], DailyReportConfig);
	        this.weeklyReport = this.convertValues(source["weeklyReport"], WeeklyReportConfig);
	        this.outputDirectory = source["outputDirectory"];
	        this.outputFormats = source["outputFormats"];
	        this.retentionDays = source["retentionDays"];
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
	export class Service {
	
	
	    static createFrom(source: any = {}) {
	        return new Service(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class WatchConfig {
	    paths: string[];
	    fileExtensions: string[];
	    excludePatterns: string[];
	    scanInterval: number;
	    changeDetection: string;
	    followSymlinks: boolean;
	    maxFileSize: number;
	    gitEnabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WatchConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.paths = source["paths"];
	        this.fileExtensions = source["fileExtensions"];
	        this.excludePatterns = source["excludePatterns"];
	        this.scanInterval = source["scanInterval"];
	        this.changeDetection = source["changeDetection"];
	        this.followSymlinks = source["followSymlinks"];
	        this.maxFileSize = source["maxFileSize"];
	        this.gitEnabled = source["gitEnabled"];
	    }
	}
	
	export class WorkSchedule {
	    enabled: boolean;
	    timezone: string;
	    workdays: number[];
	    startTime: string;
	    endTime: string;
	    pauseOutsideWorkTime: boolean;
	    holidays: string[];
	
	    static createFrom(source: any = {}) {
	        return new WorkSchedule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.timezone = source["timezone"];
	        this.workdays = source["workdays"];
	        this.startTime = source["startTime"];
	        this.endTime = source["endTime"];
	        this.pauseOutsideWorkTime = source["pauseOutsideWorkTime"];
	        this.holidays = source["holidays"];
	    }
	}
	export class Workspace {
	    id: string;
	    name: string;
	    description: string;
	    status: string;
	    watchConfig: WatchConfig;
	    workSchedule: WorkSchedule;
	    reportConfig: ReportConfig;
	    aiConfig: AIConfigReference;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Workspace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.status = source["status"];
	        this.watchConfig = this.convertValues(source["watchConfig"], WatchConfig);
	        this.workSchedule = this.convertValues(source["workSchedule"], WorkSchedule);
	        this.reportConfig = this.convertValues(source["reportConfig"], ReportConfig);
	        this.aiConfig = this.convertValues(source["aiConfig"], AIConfigReference);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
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
	export class WorkspaceCreateRequest {
	    name: string;
	    description: string;
	    watchConfig: WatchConfig;
	    workSchedule: WorkSchedule;
	    reportConfig: ReportConfig;
	    aiConfig: AIConfigReference;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceCreateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.watchConfig = this.convertValues(source["watchConfig"], WatchConfig);
	        this.workSchedule = this.convertValues(source["workSchedule"], WorkSchedule);
	        this.reportConfig = this.convertValues(source["reportConfig"], ReportConfig);
	        this.aiConfig = this.convertValues(source["aiConfig"], AIConfigReference);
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
	export class WorkspaceListItem {
	    id: string;
	    name: string;
	    description: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceListItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.status = source["status"];
	    }
	}
	export class WorkspaceListRequest {
	    page: number;
	    pageSize: number;
	    keyword: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceListRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.keyword = source["keyword"];
	        this.status = source["status"];
	    }
	}
	export class WorkspaceUpdateRequest {
	    id: string;
	    name: string;
	    description: string;
	    watchConfig: WatchConfig;
	    workSchedule: WorkSchedule;
	    reportConfig: ReportConfig;
	    aiConfig: AIConfigReference;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceUpdateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.watchConfig = this.convertValues(source["watchConfig"], WatchConfig);
	        this.workSchedule = this.convertValues(source["workSchedule"], WorkSchedule);
	        this.reportConfig = this.convertValues(source["reportConfig"], ReportConfig);
	        this.aiConfig = this.convertValues(source["aiConfig"], AIConfigReference);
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

