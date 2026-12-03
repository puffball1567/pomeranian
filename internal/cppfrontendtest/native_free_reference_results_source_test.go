package cppfrontendtest

const nativeFreeReferenceSource = `import cpp {Create,Reset,Live,Created,Released,Bump,Stable,Choose,ChooseMut,Pick,StaticRead,StaticTake,ReadBool,RefBool,TakeBool,InspectBool,ReadI8,RefI8,TakeI8,InspectI8,ReadU8,RefU8,TakeU8,InspectU8,ReadI16,RefI16,TakeI16,InspectI16,ReadU16,RefU16,TakeU16,InspectU16,ReadI32,RefI32,TakeI32,InspectI32,ReadU32,RefU32,TakeU32,InspectU32,ReadI64,RefI64,TakeI64,InspectI64,ReadU64,RefU64,TakeU64,InspectU64,ReadF32,RefF32,TakeF32,InspectF32,ReadF64,RefF64,TakeF64,InspectF64,ReadMode,RefMode,TakeMode,InspectMode} from "references";
type Number=CppObject<"api.hpp","free_ref_results::Number">;
function Snapshot(value:Number):uint64{return StaticRead(value);}
function Change(value:Number,n:uint64):uint64{return Bump(value,n);}
function Finish(value:Number):uint64{return StaticTake(value);}
function Work(x:uint64,y:uint64):{words:[48]uint64,narrow:[4]float32,wide:[4]float64}{
 let a=Create(x);
 const read_boolean=ReadBool(a);
 const ref_boolean=RefBool(a);
 const owner_take_boolean=Create(x);const take_boolean=TakeBool(owner_take_boolean);
 const owner_inspect_boolean=Create(x);const inspect_boolean=InspectBool(owner_inspect_boolean);
 const read_i8=ReadI8(a);
 const ref_i8=RefI8(a);
 const owner_take_i8=Create(x);const take_i8=TakeI8(owner_take_i8);
 const owner_inspect_i8=Create(x);const inspect_i8=InspectI8(owner_inspect_i8);
 const read_u8=ReadU8(a);
 const ref_u8=RefU8(a);
 const owner_take_u8=Create(x);const take_u8=TakeU8(owner_take_u8);
 const owner_inspect_u8=Create(x);const inspect_u8=InspectU8(owner_inspect_u8);
 const read_i16=ReadI16(a);
 const ref_i16=RefI16(a);
 const owner_take_i16=Create(x);const take_i16=TakeI16(owner_take_i16);
 const owner_inspect_i16=Create(x);const inspect_i16=InspectI16(owner_inspect_i16);
 const read_u16=ReadU16(a);
 const ref_u16=RefU16(a);
 const owner_take_u16=Create(x);const take_u16=TakeU16(owner_take_u16);
 const owner_inspect_u16=Create(x);const inspect_u16=InspectU16(owner_inspect_u16);
 const read_i32=ReadI32(a);
 const ref_i32=RefI32(a);
 const owner_take_i32=Create(x);const take_i32=TakeI32(owner_take_i32);
 const owner_inspect_i32=Create(x);const inspect_i32=InspectI32(owner_inspect_i32);
 const read_u32=ReadU32(a);
 const ref_u32=RefU32(a);
 const owner_take_u32=Create(x);const take_u32=TakeU32(owner_take_u32);
 const owner_inspect_u32=Create(x);const inspect_u32=InspectU32(owner_inspect_u32);
 const read_i64=ReadI64(a);
 const ref_i64=RefI64(a);
 const owner_take_i64=Create(x);const take_i64=TakeI64(owner_take_i64);
 const owner_inspect_i64=Create(x);const inspect_i64=InspectI64(owner_inspect_i64);
 const read_u64=ReadU64(a);
 const ref_u64=RefU64(a);
 const owner_take_u64=Create(x);const take_u64=TakeU64(owner_take_u64);
 const owner_inspect_u64=Create(x);const inspect_u64=InspectU64(owner_inspect_u64);
 const read_f32=ReadF32(a);
 const ref_f32=RefF32(a);
 const owner_take_f32=Create(x);const take_f32=TakeF32(owner_take_f32);
 const owner_inspect_f32=Create(x);const inspect_f32=InspectF32(owner_inspect_f32);
 const read_f64=ReadF64(a);
 const ref_f64=RefF64(a);
 const owner_take_f64=Create(x);const take_f64=TakeF64(owner_take_f64);
 const owner_inspect_f64=Create(x);const inspect_f64=InspectF64(owner_inspect_f64);
 const read_mode=ReadMode(a);
 const ref_mode=RefMode(a);
 const owner_take_mode=Create(x);const take_mode=TakeMode(owner_take_mode);
 const owner_inspect_mode=Create(x);const inspect_mode=InspectMode(owner_inspect_mode);
 const saved=Change(a,y);Change(a,uint64(7));const after=Snapshot(a);assert(Choose(a,a,true)==after);
 let b=Create(y);const first=(y&uint64(1))!=uint64(0);
 const chosen=Choose(a,b,first);const changed=ChooseMut(a,b,first);Change(b,uint64(3));const afterB=ReadU64(b);
 const c=Create(x+1);const d=Create(y+2);const picked=Pick(c,d,first);
 const e=Create(x+3);const stable=Stable(e);const f=Create(x+4);const finished=Finish(f);
 return {words:[read_boolean?uint64(1):uint64(0),ref_boolean?uint64(1):uint64(0),take_boolean?uint64(1):uint64(0),inspect_boolean?uint64(1):uint64(0),uint64(int64(read_i8)),uint64(int64(ref_i8)),uint64(int64(take_i8)),uint64(int64(inspect_i8)),uint64(read_u8),uint64(ref_u8),uint64(take_u8),uint64(inspect_u8),uint64(int64(read_i16)),uint64(int64(ref_i16)),uint64(int64(take_i16)),uint64(int64(inspect_i16)),uint64(read_u16),uint64(ref_u16),uint64(take_u16),uint64(inspect_u16),uint64(int64(read_i32)),uint64(int64(ref_i32)),uint64(int64(take_i32)),uint64(int64(inspect_i32)),uint64(read_u32),uint64(ref_u32),uint64(take_u32),uint64(inspect_u32),uint64(int64(read_i64)),uint64(int64(ref_i64)),uint64(int64(take_i64)),uint64(int64(inspect_i64)),uint64(read_u64),uint64(ref_u64),uint64(take_u64),uint64(inspect_u64),uint64(enumValue(read_mode)),uint64(enumValue(ref_mode)),uint64(enumValue(take_mode)),uint64(enumValue(inspect_mode)),saved,after,chosen,changed,afterB,picked,stable,finished],narrow:[read_f32,ref_f32,take_f32,inspect_f32],wide:[read_f64,ref_f64,take_f64,inspect_f64]};
}
function Evaluate(x:uint64,y:uint64):{words:[48]uint64,narrow:[4]float32,wide:[4]float64,state:[3]uint64}{Reset();const r=Work(x,y);return {...r,state:[Live(),Created(),Released()]};}
function result():int64{return 42;}
`
