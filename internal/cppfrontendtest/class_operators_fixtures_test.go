package cppfrontendtest

const classOperatorsDefinition = `class Word {
 value:uint64;
 operator +(other:Word):Word{return new Word(this.value+other.value);}
 operator +(other:uint64):Word{return new Word(this.value+other);}
 operator +():Word{return new Word(this.value);}
 operator -(other:Word):Word{return new Word(this.value-other.value);}
 operator -():Word{return new Word(uint64(0)-this.value);}
 operator *(other:Word):Word{return new Word(this.value*other.value);}
 operator /(other:Word):Word{return new Word(this.value/(other.value|uint64(1)));}
 operator %(other:Word):Word{return new Word(this.value%(other.value|uint64(1)));}
 operator &(other:Word):Word{return new Word(this.value&other.value);}
 operator |(other:Word):Word{return new Word(this.value|other.value);}
 operator ^(other:Word):Word{return new Word(this.value^other.value);}
 operator <<(other:uint64):Word{return new Word(this.value<<(other&uint64(63)));}
 operator >>(other:uint64):Word{return new Word(this.value>>(other&uint64(63)));}
 operator ~():Word{return new Word(~this.value);}
 operator !():boolean{return this.value==uint64(0);}
 operator ==(other:Word):boolean{return (this.value&uint64(255))==(other.value&uint64(255));}
 operator <(other:Word):boolean{return this.value<other.value;}
 operator <=(other:Word):boolean{return this.value<=other.value;}
 operator >(other:Word):boolean{return this.value>other.value;}
 operator >=(other:Word):boolean{return this.value>=other.value;}
 Plain():uint64{return this.value;}
}
`
const classOperatorsEvaluation = `function Evaluate(x:uint64,y:uint64):{values:[13]uint64,flags:[9]boolean}{
 const a=new Word(x);const b=new Word(y);const alias=a;
 const plus=a+b;const added=a+uint64(7);const minus=a-b;const times=a*b;const div=a/b;const mod=a%b;
 const band=a&b;const bor=a|b;const bxor=a^b;const neg=-a;const positive=+a;const complement=~a;
 const left=a<<y;const right=a>>y;
 return {values:[plus.value,added.Plain(),minus.value,times.value,div.value,mod.value,band.value,bor.value,bxor.value,neg.value,positive.value,complement.value,left.value^right.value],
 flags:[!a,a==b,a!=b,a<b,a<=b,a>b,a>=b,alias==a,(new Word(x+uint64(256)))==a]};
}
function result():int64{return 42;}`
