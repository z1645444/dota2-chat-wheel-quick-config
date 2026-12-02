export namespace catalog {
	
	export class AltClickPing {
	    key: string;
	    label: string;
	    how: string;
	
	    static createFrom(source: any = {}) {
	        return new AltClickPing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.how = source["how"];
	    }
	}
	export class PhraseItem {
	    id: number;
	    categoryId: string;
	    phrase: string;
	    phraseZh: string;
	    labelZh: string;
	    phraseRu?: string;
	    labelRu?: string;
	    note?: string;
	    legacy: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PhraseItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.categoryId = source["categoryId"];
	        this.phrase = source["phrase"];
	        this.phraseZh = source["phraseZh"];
	        this.labelZh = source["labelZh"];
	        this.phraseRu = source["phraseRu"];
	        this.labelRu = source["labelRu"];
	        this.note = source["note"];
	        this.legacy = source["legacy"];
	    }
	}
	export class Category {
	    id: string;
	    name: string;
	    nameZh: string;
	    nameRu?: string;
	    items: PhraseItem[];
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.nameZh = source["nameZh"];
	        this.nameRu = source["nameRu"];
	        this.items = this.convertValues(source["items"], PhraseItem);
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

export namespace config {
	
	export class SlotDiff {
	    slot: number;
	    old: number;
	    new: number;
	    oldEmoticon: number;
	    clearEmoticon: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SlotDiff(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.slot = source["slot"];
	        this.old = source["old"];
	        this.new = source["new"];
	        this.oldEmoticon = source["oldEmoticon"];
	        this.clearEmoticon = source["clearEmoticon"];
	    }
	}
	export class ApplyResult {
	    skipped: boolean;
	    changed: SlotDiff[];
	    backupId: string;
	    targetPath: string;
	
	    static createFrom(source: any = {}) {
	        return new ApplyResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.skipped = source["skipped"];
	        this.changed = this.convertValues(source["changed"], SlotDiff);
	        this.backupId = source["backupId"];
	        this.targetPath = source["targetPath"];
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
	export class BackupEntry {
	    id: string;
	    time: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new BackupEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.size = source["size"];
	    }
	}
	export class FallbackExport {
	    singleLine: string;
	    multiLine: string;
	    cfgContent: string;
	
	    static createFrom(source: any = {}) {
	        return new FallbackExport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.singleLine = source["singleLine"];
	        this.multiLine = source["multiLine"];
	        this.cfgContent = source["cfgContent"];
	    }
	}
	export class Keybinds {
	    chatWheel: string;
	    chatWheel2: string;
	    heroChatWheel: string;
	
	    static createFrom(source: any = {}) {
	        return new Keybinds(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chatWheel = source["chatWheel"];
	        this.chatWheel2 = source["chatWheel2"];
	        this.heroChatWheel = source["heroChatWheel"];
	    }
	}
	export class Preset {
	    name: string;
	    phrases: number[];
	    builtIn: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Preset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.phrases = source["phrases"];
	        this.builtIn = source["builtIn"];
	    }
	}
	
	export class WheelConfig {
	    phrases: number[];
	    emoticons: number[];
	    keybinds: Keybinds;
	    exists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WheelConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.phrases = source["phrases"];
	        this.emoticons = source["emoticons"];
	        this.keybinds = this.convertValues(source["keybinds"], Keybinds);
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

}

export namespace main {
	
	export class ApplyPreview {
	    diffs: config.SlotDiff[];
	    dotaRunning: boolean;
	    targetPath: string;
	
	    static createFrom(source: any = {}) {
	        return new ApplyPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.diffs = this.convertValues(source["diffs"], config.SlotDiff);
	        this.dotaRunning = source["dotaRunning"];
	        this.targetPath = source["targetPath"];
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
	export class BootstrapData {
	    version: string;
	    categories: catalog.Category[];
	    directions: string[];
	    altClickPings: catalog.AltClickPing[];
	    presets: config.Preset[];
	    steam?: steam.Environment;
	    backupDir: string;
	
	    static createFrom(source: any = {}) {
	        return new BootstrapData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.categories = this.convertValues(source["categories"], catalog.Category);
	        this.directions = source["directions"];
	        this.altClickPings = this.convertValues(source["altClickPings"], catalog.AltClickPing);
	        this.presets = this.convertValues(source["presets"], config.Preset);
	        this.steam = this.convertValues(source["steam"], steam.Environment);
	        this.backupDir = source["backupDir"];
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

export namespace steam {
	
	export class Account {
	    accountId: string;
	    steamId64: string;
	    personaName: string;
	    accountName: string;
	    mostRecent: boolean;
	    timestamp: number;
	    hasDotaConfig: boolean;
	    localConvarsPath: string;
	    remoteConvarsPath: string;
	    keybindsPath: string;
	    configDir: string;
	
	    static createFrom(source: any = {}) {
	        return new Account(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accountId = source["accountId"];
	        this.steamId64 = source["steamId64"];
	        this.personaName = source["personaName"];
	        this.accountName = source["accountName"];
	        this.mostRecent = source["mostRecent"];
	        this.timestamp = source["timestamp"];
	        this.hasDotaConfig = source["hasDotaConfig"];
	        this.localConvarsPath = source["localConvarsPath"];
	        this.remoteConvarsPath = source["remoteConvarsPath"];
	        this.keybindsPath = source["keybindsPath"];
	        this.configDir = source["configDir"];
	    }
	}
	export class Environment {
	    steamRoot: string;
	    detectedRoots: string[];
	    accounts: Account[];
	    gameCfgDir: string;
	    gameCfgAvailable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Environment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamRoot = source["steamRoot"];
	        this.detectedRoots = source["detectedRoots"];
	        this.accounts = this.convertValues(source["accounts"], Account);
	        this.gameCfgDir = source["gameCfgDir"];
	        this.gameCfgAvailable = source["gameCfgAvailable"];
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

