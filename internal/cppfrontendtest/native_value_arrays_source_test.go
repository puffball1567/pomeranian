package cppfrontendtest

const nativeValueArraySource = `import cpp {Create,FromArray,Replace,Nested,Empty,FreeRead,FreeTake,Mix,Increment,StaticCopy,Reset,Live,Created,Released,CopyBool,ReadBool,RefBool,TakeBool,InspectBool,CopyI8,ReadI8,RefI8,TakeI8,InspectI8,CopyU8,ReadU8,RefU8,TakeU8,InspectU8,CopyI16,ReadI16,RefI16,TakeI16,InspectI16,CopyU16,ReadU16,RefU16,TakeU16,InspectU16,CopyI32,ReadI32,RefI32,TakeI32,InspectI32,CopyU32,ReadU32,RefU32,TakeU32,InspectU32,CopyI64,ReadI64,RefI64,TakeI64,InspectI64,CopyU64,ReadU64,RefU64,TakeU64,InspectU64,CopyF32,ReadF32,RefF32,TakeF32,InspectF32,CopyF64,ReadF64,RefF64,TakeF64,InspectF64,CopyMode,ReadMode,RefMode,TakeMode,InspectMode} from "arrays";
type Grid=CppObject<"api.hpp","native_arrays::Grid">;
function Snapshot(value:Grid):[3]uint64{return FreeRead(value);}
function ReplaceValues(value:Grid,input:[3]uint64):void{Replace(value,input);}
function Finish(value:Grid):[3]uint64{return FreeTake(value);}
function Work(x:uint64,y:uint64):{words:[175]uint64,narrow:[15]float32,wide:[15]float64,empty:[0]uint64}{
 let a=Create(x);
 const copy_b=CopyBool(a);
 const read_b=ReadBool(a);
 const ref_b=RefBool(a);
 const owner_take_b=Create(x);const take_b=TakeBool(owner_take_b);
 const owner_inspect_b=Create(x);const inspect_b=InspectBool(owner_inspect_b);
 const copy_i8=CopyI8(a);
 const read_i8=ReadI8(a);
 const ref_i8=RefI8(a);
 const owner_take_i8=Create(x);const take_i8=TakeI8(owner_take_i8);
 const owner_inspect_i8=Create(x);const inspect_i8=InspectI8(owner_inspect_i8);
 const copy_u8=CopyU8(a);
 const read_u8=ReadU8(a);
 const ref_u8=RefU8(a);
 const owner_take_u8=Create(x);const take_u8=TakeU8(owner_take_u8);
 const owner_inspect_u8=Create(x);const inspect_u8=InspectU8(owner_inspect_u8);
 const copy_i16=CopyI16(a);
 const read_i16=ReadI16(a);
 const ref_i16=RefI16(a);
 const owner_take_i16=Create(x);const take_i16=TakeI16(owner_take_i16);
 const owner_inspect_i16=Create(x);const inspect_i16=InspectI16(owner_inspect_i16);
 const copy_u16=CopyU16(a);
 const read_u16=ReadU16(a);
 const ref_u16=RefU16(a);
 const owner_take_u16=Create(x);const take_u16=TakeU16(owner_take_u16);
 const owner_inspect_u16=Create(x);const inspect_u16=InspectU16(owner_inspect_u16);
 const copy_i32=CopyI32(a);
 const read_i32=ReadI32(a);
 const ref_i32=RefI32(a);
 const owner_take_i32=Create(x);const take_i32=TakeI32(owner_take_i32);
 const owner_inspect_i32=Create(x);const inspect_i32=InspectI32(owner_inspect_i32);
 const copy_u32=CopyU32(a);
 const read_u32=ReadU32(a);
 const ref_u32=RefU32(a);
 const owner_take_u32=Create(x);const take_u32=TakeU32(owner_take_u32);
 const owner_inspect_u32=Create(x);const inspect_u32=InspectU32(owner_inspect_u32);
 const copy_i64=CopyI64(a);
 const read_i64=ReadI64(a);
 const ref_i64=RefI64(a);
 const owner_take_i64=Create(x);const take_i64=TakeI64(owner_take_i64);
 const owner_inspect_i64=Create(x);const inspect_i64=InspectI64(owner_inspect_i64);
 const copy_u64=CopyU64(a);
 const read_u64=ReadU64(a);
 const ref_u64=RefU64(a);
 const owner_take_u64=Create(x);const take_u64=TakeU64(owner_take_u64);
 const owner_inspect_u64=Create(x);const inspect_u64=InspectU64(owner_inspect_u64);
 const copy_f32=CopyF32(a);
 const read_f32=ReadF32(a);
 const ref_f32=RefF32(a);
 const owner_take_f32=Create(x);const take_f32=TakeF32(owner_take_f32);
 const owner_inspect_f32=Create(x);const inspect_f32=InspectF32(owner_inspect_f32);
 const copy_f64=CopyF64(a);
 const read_f64=ReadF64(a);
 const ref_f64=RefF64(a);
 const owner_take_f64=Create(x);const take_f64=TakeF64(owner_take_f64);
 const owner_inspect_f64=Create(x);const inspect_f64=InspectF64(owner_inspect_f64);
 const copy_mode=CopyMode(a);
 const read_mode=ReadMode(a);
 const ref_mode=RefMode(a);
 const owner_take_mode=Create(x);const take_mode=TakeMode(owner_take_mode);
 const owner_inspect_mode=Create(x);const inspect_mode=InspectMode(owner_inspect_mode);
 let input:[3]uint64=[x,y,x+y];let d=FromArray(input);input[0]+=uint64(1);
 const initial=Snapshot(d);ReplaceValues(d,[y,x,x^y]);const replacement=StaticCopy(d);
 let local=ReadU64(d);local[0]+=uint64(1);const after=ReadU64(d);
 const incremented=Increment([y,x,x^y]);const mixed=Mix(a,[y,x,x^y]);
 const e=FromArray([y,x,x^y]);const taken=Finish(e);const nested=Nested(a);const empty=Empty(a);
 const boolWords:[15]uint64=[copy_b[0]?uint64(1):uint64(0),copy_b[1]?uint64(1):uint64(0),copy_b[2]?uint64(1):uint64(0),read_b[0]?uint64(1):uint64(0),read_b[1]?uint64(1):uint64(0),read_b[2]?uint64(1):uint64(0),ref_b[0]?uint64(1):uint64(0),ref_b[1]?uint64(1):uint64(0),ref_b[2]?uint64(1):uint64(0),take_b[0]?uint64(1):uint64(0),take_b[1]?uint64(1):uint64(0),take_b[2]?uint64(1):uint64(0),inspect_b[0]?uint64(1):uint64(0),inspect_b[1]?uint64(1):uint64(0),inspect_b[2]?uint64(1):uint64(0)];
 const i8Words:[15]uint64=[uint64(int64(copy_i8[0])),uint64(int64(copy_i8[1])),uint64(int64(copy_i8[2])),uint64(int64(read_i8[0])),uint64(int64(read_i8[1])),uint64(int64(read_i8[2])),uint64(int64(ref_i8[0])),uint64(int64(ref_i8[1])),uint64(int64(ref_i8[2])),uint64(int64(take_i8[0])),uint64(int64(take_i8[1])),uint64(int64(take_i8[2])),uint64(int64(inspect_i8[0])),uint64(int64(inspect_i8[1])),uint64(int64(inspect_i8[2]))];
 const u8Words:[15]uint64=[uint64(copy_u8[0]),uint64(copy_u8[1]),uint64(copy_u8[2]),uint64(read_u8[0]),uint64(read_u8[1]),uint64(read_u8[2]),uint64(ref_u8[0]),uint64(ref_u8[1]),uint64(ref_u8[2]),uint64(take_u8[0]),uint64(take_u8[1]),uint64(take_u8[2]),uint64(inspect_u8[0]),uint64(inspect_u8[1]),uint64(inspect_u8[2])];
 const i16Words:[15]uint64=[uint64(int64(copy_i16[0])),uint64(int64(copy_i16[1])),uint64(int64(copy_i16[2])),uint64(int64(read_i16[0])),uint64(int64(read_i16[1])),uint64(int64(read_i16[2])),uint64(int64(ref_i16[0])),uint64(int64(ref_i16[1])),uint64(int64(ref_i16[2])),uint64(int64(take_i16[0])),uint64(int64(take_i16[1])),uint64(int64(take_i16[2])),uint64(int64(inspect_i16[0])),uint64(int64(inspect_i16[1])),uint64(int64(inspect_i16[2]))];
 const u16Words:[15]uint64=[uint64(copy_u16[0]),uint64(copy_u16[1]),uint64(copy_u16[2]),uint64(read_u16[0]),uint64(read_u16[1]),uint64(read_u16[2]),uint64(ref_u16[0]),uint64(ref_u16[1]),uint64(ref_u16[2]),uint64(take_u16[0]),uint64(take_u16[1]),uint64(take_u16[2]),uint64(inspect_u16[0]),uint64(inspect_u16[1]),uint64(inspect_u16[2])];
 const i32Words:[15]uint64=[uint64(int64(copy_i32[0])),uint64(int64(copy_i32[1])),uint64(int64(copy_i32[2])),uint64(int64(read_i32[0])),uint64(int64(read_i32[1])),uint64(int64(read_i32[2])),uint64(int64(ref_i32[0])),uint64(int64(ref_i32[1])),uint64(int64(ref_i32[2])),uint64(int64(take_i32[0])),uint64(int64(take_i32[1])),uint64(int64(take_i32[2])),uint64(int64(inspect_i32[0])),uint64(int64(inspect_i32[1])),uint64(int64(inspect_i32[2]))];
 const u32Words:[15]uint64=[uint64(copy_u32[0]),uint64(copy_u32[1]),uint64(copy_u32[2]),uint64(read_u32[0]),uint64(read_u32[1]),uint64(read_u32[2]),uint64(ref_u32[0]),uint64(ref_u32[1]),uint64(ref_u32[2]),uint64(take_u32[0]),uint64(take_u32[1]),uint64(take_u32[2]),uint64(inspect_u32[0]),uint64(inspect_u32[1]),uint64(inspect_u32[2])];
 const i64Words:[15]uint64=[uint64(int64(copy_i64[0])),uint64(int64(copy_i64[1])),uint64(int64(copy_i64[2])),uint64(int64(read_i64[0])),uint64(int64(read_i64[1])),uint64(int64(read_i64[2])),uint64(int64(ref_i64[0])),uint64(int64(ref_i64[1])),uint64(int64(ref_i64[2])),uint64(int64(take_i64[0])),uint64(int64(take_i64[1])),uint64(int64(take_i64[2])),uint64(int64(inspect_i64[0])),uint64(int64(inspect_i64[1])),uint64(int64(inspect_i64[2]))];
 const u64Words:[15]uint64=[uint64(copy_u64[0]),uint64(copy_u64[1]),uint64(copy_u64[2]),uint64(read_u64[0]),uint64(read_u64[1]),uint64(read_u64[2]),uint64(ref_u64[0]),uint64(ref_u64[1]),uint64(ref_u64[2]),uint64(take_u64[0]),uint64(take_u64[1]),uint64(take_u64[2]),uint64(inspect_u64[0]),uint64(inspect_u64[1]),uint64(inspect_u64[2])];
 const enumWords:[15]uint64=[uint64(enumValue(copy_mode[0])),uint64(enumValue(copy_mode[1])),uint64(enumValue(copy_mode[2])),uint64(enumValue(read_mode[0])),uint64(enumValue(read_mode[1])),uint64(enumValue(read_mode[2])),uint64(enumValue(ref_mode[0])),uint64(enumValue(ref_mode[1])),uint64(enumValue(ref_mode[2])),uint64(enumValue(take_mode[0])),uint64(enumValue(take_mode[1])),uint64(enumValue(take_mode[2])),uint64(enumValue(inspect_mode[0])),uint64(enumValue(inspect_mode[1])),uint64(enumValue(inspect_mode[2]))];
 const extraWords:[25]uint64=[initial[0],initial[1],initial[2],replacement[0],replacement[1],replacement[2],local[0],local[1],local[2],after[0],after[1],after[2],incremented[0],incremented[1],incremented[2],mixed[0],mixed[1],mixed[2],taken[0],taken[1],taken[2],nested[0][0],nested[0][1],nested[1][0],nested[1][1]];
 const narrow:[15]float32=[copy_f32[0],copy_f32[1],copy_f32[2],read_f32[0],read_f32[1],read_f32[2],ref_f32[0],ref_f32[1],ref_f32[2],take_f32[0],take_f32[1],take_f32[2],inspect_f32[0],inspect_f32[1],inspect_f32[2]];
 const wide:[15]float64=[copy_f64[0],copy_f64[1],copy_f64[2],read_f64[0],read_f64[1],read_f64[2],ref_f64[0],ref_f64[1],ref_f64[2],take_f64[0],take_f64[1],take_f64[2],inspect_f64[0],inspect_f64[1],inspect_f64[2]];
 return {words:[...boolWords,...i8Words,...u8Words,...i16Words,...u16Words,...i32Words,...u32Words,...i64Words,...u64Words,...enumWords,...extraWords],narrow:narrow,wide:wide,empty:empty};
}
function Evaluate(x:uint64,y:uint64):{words:[175]uint64,narrow:[15]float32,wide:[15]float64,empty:[0]uint64,state:[3]uint64}{Reset();const r=Work(x,y);return {...r,state:[Live(),Created(),Released()]};}
function result():int64{return 42;}
`
