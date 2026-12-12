export namespace main {
	
	export class NewPostRequest {
	    channelIds: number[];
	    text: string;
	    filePath: string;
	    addSignature: boolean;
	    scheduledAt: string;
	
	    static createFrom(source: any = {}) {
	        return new NewPostRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.channelIds = source["channelIds"];
	        this.text = source["text"];
	        this.filePath = source["filePath"];
	        this.addSignature = source["addSignature"];
	        this.scheduledAt = source["scheduledAt"];
	    }
	}
	export class Settings {
	    theme: string;
	    aiBaseUrl: string;
	    aiModel: string;
	    aiPrompt: string;
	    aiKey?: string;
	    aiKeySet: boolean;
	    statsIntervalHours: number;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.aiBaseUrl = source["aiBaseUrl"];
	        this.aiModel = source["aiModel"];
	        this.aiPrompt = source["aiPrompt"];
	        this.aiKey = source["aiKey"];
	        this.aiKeySet = source["aiKeySet"];
	        this.statsIntervalHours = source["statsIntervalHours"];
	    }
	}

}

export namespace stats {
	
	export class Series {
	    channelId: number;
	    title: string;
	    platform: string;
	    values: number[];
	
	    static createFrom(source: any = {}) {
	        return new Series(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.channelId = source["channelId"];
	        this.title = source["title"];
	        this.platform = source["platform"];
	        this.values = source["values"];
	    }
	}
	export class Chart {
	    labels: string[];
	    series: Series[];
	
	    static createFrom(source: any = {}) {
	        return new Chart(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.labels = source["labels"];
	        this.series = this.convertValues(source["series"], Series);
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
	export class Result {
	    channelId: number;
	    title: string;
	    count: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.channelId = source["channelId"];
	        this.title = source["title"];
	        this.count = source["count"];
	        this.error = source["error"];
	    }
	}

}

export namespace store {
	
	export class Account {
	    id: number;
	    platform: string;
	    name: string;
	    method: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Account(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.platform = source["platform"];
	        this.name = source["name"];
	        this.method = source["method"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class Channel {
	    id: number;
	    accountId: number;
	    platform: string;
	    accountName: string;
	    title: string;
	    chatId: string;
	    signature: string;
	    publicUsername: string;
	    lastCount?: number;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Channel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.accountId = source["accountId"];
	        this.platform = source["platform"];
	        this.accountName = source["accountName"];
	        this.title = source["title"];
	        this.chatId = source["chatId"];
	        this.signature = source["signature"];
	        this.publicUsername = source["publicUsername"];
	        this.lastCount = source["lastCount"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class Post {
	    id: number;
	    channelId: number;
	    channelTitle: string;
	    platform: string;
	    text: string;
	    filePath: string;
	    addSignature: boolean;
	    status: string;
	    // Go type: time
	    scheduledAt: any;
	    // Go type: time
	    sentAt?: any;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Post(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.channelId = source["channelId"];
	        this.channelTitle = source["channelTitle"];
	        this.platform = source["platform"];
	        this.text = source["text"];
	        this.filePath = source["filePath"];
	        this.addSignature = source["addSignature"];
	        this.status = source["status"];
	        this.scheduledAt = this.convertValues(source["scheduledAt"], null);
	        this.sentAt = this.convertValues(source["sentAt"], null);
	        this.error = source["error"];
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
	export class Stats {
	    sentToday: number;
	    scheduled: number;
	    failed: number;
	    channels: number;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sentToday = source["sentToday"];
	        this.scheduled = source["scheduled"];
	        this.failed = source["failed"];
	        this.channels = source["channels"];
	    }
	}

}

