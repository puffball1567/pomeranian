package cppfrontendtest

const nativeStringValueSource = `
import cpp {Create,FromView,CopyText,ReadText,MutableText,RvalueText,ConstRvalueText,TextView,EmptyView,WriteValue,WriteView,EqualText,FinishText,FinishMutable,FinishConst,StaticCreate,FreeRead,FreeTake,AppendView,Reset,Live,Created,Released} from "text";
type Text=CppObject<"api.hpp","native_strings::Text">;
function Snapshot(value:Text):string{return FreeRead(value);}
function Write(value:Text,text:string):void{WriteValue(value,text);}
function Finish(value:Text):string{return FreeTake(value);}
function Work(x:string,y:string):{values:[17]string,flags:[1]uint64}{
 let a=Create(x);
 const copied=CopyText(a);const read=ReadText(a);const mutable=MutableText(a);
 const rvalue=RvalueText(a);const constRvalue=ConstRvalueText(a);const unchanged=ReadText(a);
 const view=TextView(a);const empty=EmptyView(a);
 Write(a,y);const after=Snapshot(a);const appended=AppendView(a,x);const rechecked=ReadText(a);
 const equal=EqualText(a,y+x);
 const b=Create(x);const consumed=FinishText(b);const c=Create(y);const moved=FinishMutable(c);
 const d=Create(x+y);const constMoved=FinishConst(d);
 let e=FromView(y);const viewConstructed=TextView(e);WriteView(e,x);const viewChanged=CopyText(e);
 const f=StaticCreate(x);const staticValue=Finish(f);
 return {values:[copied,read,mutable,rvalue,constRvalue,unchanged,view,empty,after,appended,rechecked,consumed,moved,constMoved,viewConstructed,viewChanged,staticValue],flags:[equal?uint64(1):uint64(0)]};
}
function Evaluate(x:string,y:string):{values:[17]string,flags:[1]uint64,state:[3]uint64}{Reset();const r=Work(x,y);return {...r,state:[Live(),Created(),Released()]};}
function result():int64{return 42;}
`
