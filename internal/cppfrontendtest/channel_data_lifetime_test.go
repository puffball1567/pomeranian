package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testChannelDataWaiters(t *testing.T) {
	source := `type P={value:[2]int64};
function Send(c:Channel<P>):int64{return channelSend(c,{value:[9,9]})?99:3;}
function Read(c:Channel<P>):int64{const r=channelReceive(c);return r.ok?99:r.value.value[0]+7;}
function result():int64{
 const full=new Channel<P>(1);const empty=new Channel<P>(1);
 if(!channelHas(full)||!channelHas(empty)){return -1;}
 channelSend(full,{value:[1,2]});
 const sender=startTask(Send,full);const reader=startTask(Read,empty);
 channelClose(full);channelClose(empty);
 const w=taskJoin(sender);const r=taskJoin(reader);const retained=channelReceive(full);const drained=channelReceive(full);
 return w.value+r.value+retained.value.value[0]+(w.ok&&r.ok&&retained.ok&&!drained.ok?17:0);
}`
	m, cpp := channelNativeProgram(t, source)
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<64;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkMapNativeModes(t, cpp, "", strings.Repeat("28\n", 64), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
}

func testChannelDataEmptyShapes(t *testing.T) {
	source := `function result():int64{
 const records=new Channel<{}>(1);const arrays=new Channel<[0]{v:float64}>(1);
 const record:{}={};const array:[0]{v:float64}=[];
 const sent=channelSend(records,record)&&channelSend(arrays,array);
 channelClose(records);channelClose(arrays);
 const a=channelReceive(records);const b=channelReceive(arrays);const end=channelReceive(arrays);
 return sent&&a.ok&&b.ok&&!end.ok&&len(b.value)==0?42:0;
}`
	m, cpp := channelNativeProgram(t, source)
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"}, "-pthread")
}
