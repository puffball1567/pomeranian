package cppfrontendtest

func taskDataPromotions() []string {
	return []string{
		`function Work(v:int64):int64{const r={overflow:true,value:float64(v)};return v;}function result():int64{startTask(Work,1);return 0;}`,
		`function Work(v:int64):int64{const r={ok:true,value:v,tag:1};return r.value;}function result():int64{startTask(Work,1);return 0;}`,
		`function Work(v:int64):int64{const r={ok:true,value:[v]};return v;}function result():int64{startTask(Work,1);return 0;}`,
		`function Helper(v:int64):{value:int64}{return {value:v};}function Work(v:int64):int64{return Helper(v).value;}function result():int64{startTask(Work,1);return 0;}`,
		`function Helper(r:{value:int64}):int64{return r.value;}function Work(v:int64):int64{return Helper({value:v});}function result():int64{startTask(Work,1);return 0;}`,
		`function Work(v:float64):{ok:boolean,value:int64}{return tryInteger<int64>(v);}function result():int64{startTask(Work,1.5);return 0;}`,
		`function Work(v:{ok:boolean,value:int64}):int64{return v.value;}function result():int64{startTask(Work,{ok:true,value:1});return 0;}`,
		`function Work(v:float32):uint32{const bytes=bitCast<[4]uint8>(v);return uint32(bytes[0]);}function result():int64{startTask(Work,float32(1));return 0;}`,
	}
}
