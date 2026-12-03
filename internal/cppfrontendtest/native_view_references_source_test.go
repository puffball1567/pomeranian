package cppfrontendtest

const nativeViewReferenceSource = `
import cpp {CreateBorrow,CreateMove,CreateConst,Read,Reference,Rvalue,ConstRvalue,Finish,FinishMutable,FinishConst,Write,FreeRead,FreeTake,EchoBorrow,EchoMove,EchoConst,EchoLvalue,Shift,Store,GlobalReference,GlobalRead,GlobalMove,GlobalConst,EmptyReference,EmptyRead,EmptyMove,EmptyConst,Clear,Reset,Live,Created,Released,Borrowed,Moved,ConstMoved} from "views";
function Work(x:string,y:string):[25]string{
 let a=CreateBorrow(x);const b=CreateMove(y),c=CreateConst(x+y);
 const read=Read(a),reference=Reference(a),rvalue=Rvalue(a),constRvalue=ConstRvalue(a);
 Write(a,y);const after=Read(a);const finished=Finish(a);const mutableFinished=FinishMutable(b),constFinished=FinishConst(c);
 const d=CreateBorrow(x);const freeRead=FreeRead(d),freeTake=FreeTake(d);
 const eb=EchoBorrow(x),em=EchoMove(x),ec=EchoConst(y),el=EchoLvalue(x+y),shifted=Shift(x);
 Store(x+y);const g1=GlobalReference(),g2=GlobalRead(),g3=GlobalMove(),g4=GlobalConst();Clear();
 const e1=EmptyReference(),e2=EmptyRead(),e3=EmptyMove(),e4=EmptyConst();
 return [read,reference,rvalue,constRvalue,after,finished,mutableFinished,constFinished,freeRead,freeTake,eb,em,ec,el,shifted,g1,g2,g3,g4,e1,e2,e3,e4,x,y];
}
function Evaluate(x:string,y:string):{values:[25]string,state:[6]uint64}{Reset();const values=Work(x,y);return {values:values,state:[Live(),Created(),Released(),Borrowed(),Moved(),ConstMoved()]};}
function result():int64{return 42;}
`
