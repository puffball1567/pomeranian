package cppfrontendtest

const nativeStringArgumentSource = `
import cpp {CreateMove,CreateConstMove,CreateView,StaticCreateMove,StaticCreateConstMove,StaticCreateView,ReplaceMove,ReplaceConstMove,ReplaceView,FreeReplaceMove,FreeReplaceConstMove,FreeReplaceView,ReadText,EqualView,Reset,Live,Created,Released,Moves,ConstMoves,Views} from "arguments";
function Work(x:string,y:string):{values:[18]string,flags:[1]uint64}{
 let a=CreateMove(x);let b=CreateConstMove(y);let c=CreateView(x+y);
 const first=ReadText(a),second=ReadText(b),third=ReadText(c);
 const m1=ReplaceMove(a,y),m2=ReplaceConstMove(a,x),m3=ReplaceView(a,x+y);
 const f1=FreeReplaceMove(b,x),f2=FreeReplaceConstMove(b,y),f3=FreeReplaceView(b,x+y);
 const d=StaticCreateMove(x),e=StaticCreateConstMove(y),f=StaticCreateView(x+y);
 const s1=ReadText(d),s2=ReadText(e),s3=ReadText(f);
 let argument=x+y;const c1=ReplaceMove(c,argument),c2=ReplaceConstMove(c,argument),c3=ReplaceView(c,argument);
 const equal=EqualView(c,argument);
 return {values:[first,second,third,m1,m2,m3,f1,f2,f3,s1,s2,s3,c1,c2,c3,x,y,argument],flags:[equal?uint64(1):uint64(0)]};
}
function Evaluate(x:string,y:string):{values:[18]string,flags:[1]uint64,state:[6]uint64}{Reset();const r=Work(x,y);return {...r,state:[Live(),Created(),Released(),Moves(),ConstMoves(),Views()]};}
function result():int64{return 42;}
`
