package cppfrontendtest

const nativeStringArraySource = `
import cpp {CreateBorrow,CreateMove,CreateConst,CreateValue,Copy,Read,Reference,Rvalue,ConstRvalue,Finish,ReplaceValue,ReplaceBorrow,ReplaceMove,ReplaceConst,FreeRead,FreeTake,EchoBorrow,EchoMove,EchoConst,Empty,Store,Clear,Reverse,Reset,Live,Created,Released,Borrowed,Moved,ConstMoved,Valued,GlobalReference,GlobalRead,GlobalMove,GlobalConst} from "strings";
function Work(x:string,y:string):[25][2]string {
 const input:[2]string=[x,y],reverse:[2]string=[y,x];
 let a=CreateBorrow(input);const b=CreateMove(reverse),c=CreateConst(input),d=CreateValue(input,uint8(0));
 assert(Read(b)==reverse);assert(Read(c)==input);
 const read=Read(a),reference=Reference(a),rvalue=Rvalue(a),constRvalue=ConstRvalue(a),copy=Copy(a),afterRvalue=Read(a);
 ReplaceValue(a,reverse);const afterValue=Read(a);
 ReplaceBorrow(a,input);const afterBorrow=Read(a);
 ReplaceMove(a,reverse);const afterMove=Read(a);
 ReplaceConst(a,input);const afterConst=Read(a);
 const finished=Finish(a),freeRead=FreeRead(d),freeTake=FreeTake(d);
 const eb=EchoBorrow(input),em=EchoMove(input),ec=EchoConst(reverse);
 Store(input);const g1=GlobalReference(),g2=GlobalRead(),g3=GlobalMove(),g4=GlobalConst(),afterGlobal=GlobalRead();Clear();
 const nested=Reverse([input,reverse]);
 const empty:[0]string=[];const returned=Empty(empty);assert(len(returned)==0);
 assert(input==[x,y]);assert(reverse==[y,x]);
 return [read,reference,rvalue,constRvalue,copy,afterRvalue,afterValue,afterBorrow,afterMove,afterConst,finished,freeRead,freeTake,eb,em,ec,g1,g2,g3,g4,afterGlobal,nested[0],nested[1],input,reverse];
}
function Evaluate(x:string,y:string):{values:[25][2]string,state:[7]uint64} {
 Reset();const values=Work(x,y);
 return {values:values,state:[Live(),Created(),Released(),Borrowed(),Moved(),ConstMoved(),Valued()]};
}
function result():int64{return 42;}
`
