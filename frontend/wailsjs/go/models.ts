export namespace cursor {
	
	export class ApplyResult {
	    applied: boolean;
	    schemeName: string;
	    targetDir: string;
	    verifiedSlots: number;
	    totalSlots: number;
	    conflictFiles: string[];
	    skippedFiles: string[];
	    backupCreated: boolean;
	    refreshed: boolean;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new ApplyResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.applied = source["applied"];
	        this.schemeName = source["schemeName"];
	        this.targetDir = source["targetDir"];
	        this.verifiedSlots = source["verifiedSlots"];
	        this.totalSlots = source["totalSlots"];
	        this.conflictFiles = source["conflictFiles"];
	        this.skippedFiles = source["skippedFiles"];
	        this.backupCreated = source["backupCreated"];
	        this.refreshed = source["refreshed"];
	        this.warnings = source["warnings"];
	    }
	}
	export class CursorSizeResult {
	    size: number;
	    applied: boolean;
	    backupCreated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CursorSizeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.size = source["size"];
	        this.applied = source["applied"];
	        this.backupCreated = source["backupCreated"];
	    }
	}
	export class CursorSlot {
	    key: string;
	    displayName: string;
	    description: string;
	    fileName: string;
	    isAnimated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CursorSlot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.displayName = source["displayName"];
	        this.description = source["description"];
	        this.fileName = source["fileName"];
	        this.isAnimated = source["isAnimated"];
	    }
	}
	export class InstallStatus {
	    schemeRegistered: boolean;
	    isActive: boolean;
	    currentSchemeName: string;
	    cursorBaseSize: number;
	    resourcesReady: boolean;
	    hasBackup: boolean;
	    targetDir: string;
	    missingFiles: string[];
	    conflictFiles: string[];
	    verifiedSlots: number;
	    totalSlots: number;
	
	    static createFrom(source: any = {}) {
	        return new InstallStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemeRegistered = source["schemeRegistered"];
	        this.isActive = source["isActive"];
	        this.currentSchemeName = source["currentSchemeName"];
	        this.cursorBaseSize = source["cursorBaseSize"];
	        this.resourcesReady = source["resourcesReady"];
	        this.hasBackup = source["hasBackup"];
	        this.targetDir = source["targetDir"];
	        this.missingFiles = source["missingFiles"];
	        this.conflictFiles = source["conflictFiles"];
	        this.verifiedSlots = source["verifiedSlots"];
	        this.totalSlots = source["totalSlots"];
	    }
	}
	export class RestoreResult {
	    restored: boolean;
	    usedBackup: boolean;
	    schemeName: string;
	    refreshed: boolean;
	    verified: boolean;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new RestoreResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.restored = source["restored"];
	        this.usedBackup = source["usedBackup"];
	        this.schemeName = source["schemeName"];
	        this.refreshed = source["refreshed"];
	        this.verified = source["verified"];
	        this.warnings = source["warnings"];
	    }
	}
	export class ThemeInfo {
	    name: string;
	    schemeName: string;
	    author: string;
	    sourceRepo: string;
	    license: string;
	    totalSlots: number;
	    slots: CursorSlot[];
	    installDir: string;
	    previewData?: string;
	
	    static createFrom(source: any = {}) {
	        return new ThemeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.schemeName = source["schemeName"];
	        this.author = source["author"];
	        this.sourceRepo = source["sourceRepo"];
	        this.license = source["license"];
	        this.totalSlots = source["totalSlots"];
	        this.slots = this.convertValues(source["slots"], CursorSlot);
	        this.installDir = source["installDir"];
	        this.previewData = source["previewData"];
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
	export class UninstallResult {
	    uninstalled: boolean;
	    restoredFirst: boolean;
	    schemeRemoved: boolean;
	    removedFiles: string[];
	    preservedFiles: string[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new UninstallResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uninstalled = source["uninstalled"];
	        this.restoredFirst = source["restoredFirst"];
	        this.schemeRemoved = source["schemeRemoved"];
	        this.removedFiles = source["removedFiles"];
	        this.preservedFiles = source["preservedFiles"];
	        this.warnings = source["warnings"];
	    }
	}

}

export namespace main {
	
	export class APIResponse_nailong_installer_internal_cursor_ApplyResult_ {
	    success: boolean;
	    message: string;
	    data: cursor.ApplyResult;
	
	    static createFrom(source: any = {}) {
	        return new APIResponse_nailong_installer_internal_cursor_ApplyResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.data = this.convertValues(source["data"], cursor.ApplyResult);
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
	export class APIResponse_nailong_installer_internal_cursor_CursorSizeResult_ {
	    success: boolean;
	    message: string;
	    data: cursor.CursorSizeResult;
	
	    static createFrom(source: any = {}) {
	        return new APIResponse_nailong_installer_internal_cursor_CursorSizeResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.data = this.convertValues(source["data"], cursor.CursorSizeResult);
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
	export class APIResponse_nailong_installer_internal_cursor_InstallStatus_ {
	    success: boolean;
	    message: string;
	    data: cursor.InstallStatus;
	
	    static createFrom(source: any = {}) {
	        return new APIResponse_nailong_installer_internal_cursor_InstallStatus_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.data = this.convertValues(source["data"], cursor.InstallStatus);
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
	export class APIResponse_nailong_installer_internal_cursor_RestoreResult_ {
	    success: boolean;
	    message: string;
	    data: cursor.RestoreResult;
	
	    static createFrom(source: any = {}) {
	        return new APIResponse_nailong_installer_internal_cursor_RestoreResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.data = this.convertValues(source["data"], cursor.RestoreResult);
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
	export class APIResponse_nailong_installer_internal_cursor_ThemeInfo_ {
	    success: boolean;
	    message: string;
	    data: cursor.ThemeInfo;
	
	    static createFrom(source: any = {}) {
	        return new APIResponse_nailong_installer_internal_cursor_ThemeInfo_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.data = this.convertValues(source["data"], cursor.ThemeInfo);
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
	export class APIResponse_nailong_installer_internal_cursor_UninstallResult_ {
	    success: boolean;
	    message: string;
	    data: cursor.UninstallResult;
	
	    static createFrom(source: any = {}) {
	        return new APIResponse_nailong_installer_internal_cursor_UninstallResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.data = this.convertValues(source["data"], cursor.UninstallResult);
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
	export class APIResponse_nailong_installer_internal_platform_SystemInfo_ {
	    success: boolean;
	    message: string;
	    data: platform.SystemInfo;
	
	    static createFrom(source: any = {}) {
	        return new APIResponse_nailong_installer_internal_platform_SystemInfo_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.data = this.convertValues(source["data"], platform.SystemInfo);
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

export namespace platform {
	
	export class SystemInfo {
	    osName: string;
	    osBuild: number;
	    isWindows1011: boolean;
	    architecture: string;
	    hasWriteAccess: boolean;
	    webView2Available: boolean;
	    webView2Version: string;
	    resourcesReady: boolean;
	    themeInstalled: boolean;
	    themeActive: boolean;
	    installDir: string;
	    missingFiles: string[];
	    conflictFiles: string[];
	
	    static createFrom(source: any = {}) {
	        return new SystemInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.osName = source["osName"];
	        this.osBuild = source["osBuild"];
	        this.isWindows1011 = source["isWindows1011"];
	        this.architecture = source["architecture"];
	        this.hasWriteAccess = source["hasWriteAccess"];
	        this.webView2Available = source["webView2Available"];
	        this.webView2Version = source["webView2Version"];
	        this.resourcesReady = source["resourcesReady"];
	        this.themeInstalled = source["themeInstalled"];
	        this.themeActive = source["themeActive"];
	        this.installDir = source["installDir"];
	        this.missingFiles = source["missingFiles"];
	        this.conflictFiles = source["conflictFiles"];
	    }
	}

}

