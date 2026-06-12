export namespace report {
	
	export class TransactionFilter {
	    AccountIDs: number[];
	    PayeeIDs: number[];
	    CategoryIDs: number[];
	    TagIDs: number[];
	    // Go type: money
	    MinAmount: any;
	    // Go type: money
	    MaxAmount: any;
	    Text: string;
	    Paymodes: number[];
	    MinDate: number;
	    MaxDate: number;
	    Statuses: number[];
	    IncludeNormalExpense: boolean;
	    IncludeNormalIncome: boolean;
	    IncludeTransferExpense: boolean;
	    IncludeTransferIncome: boolean;
	    ExcludeNonBalanceable: boolean;
	    IncludeRemind: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TransactionFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.AccountIDs = source["AccountIDs"];
	        this.PayeeIDs = source["PayeeIDs"];
	        this.CategoryIDs = source["CategoryIDs"];
	        this.TagIDs = source["TagIDs"];
	        this.MinAmount = this.convertValues(source["MinAmount"], null);
	        this.MaxAmount = this.convertValues(source["MaxAmount"], null);
	        this.Text = source["Text"];
	        this.Paymodes = source["Paymodes"];
	        this.MinDate = source["MinDate"];
	        this.MaxDate = source["MaxDate"];
	        this.Statuses = source["Statuses"];
	        this.IncludeNormalExpense = source["IncludeNormalExpense"];
	        this.IncludeNormalIncome = source["IncludeNormalIncome"];
	        this.IncludeTransferExpense = source["IncludeTransferExpense"];
	        this.IncludeTransferIncome = source["IncludeTransferIncome"];
	        this.ExcludeNonBalanceable = source["ExcludeNonBalanceable"];
	        this.IncludeRemind = source["IncludeRemind"];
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

