# [변환](#conversions)

변환은 식의 [타입](/Types/)을 변환이 지정하는 타입으로 변경한다. 변환은 소스 코드에 문자 그대로 나타날 수도 있고, 식이 나타나는 문맥에 의해 *암시*될 수도 있다.

*명시적* 변환은 `T(x)` 형태의 식이며, 여기서 `T`는 타입이고 `x`는 타입 `T`로 변환될 수 있는 식이다.

<pre class="ebnf">
<a id="Conversion">Conversion</a> = <a href="/Types/#Type">Type</a> "(" <a href="/Expressions/operators.html#Expression">Expression</a> [ "," ] ")" .
</pre>

타입이 `*`나 `<-` 연산자로 시작하거나, `func` 키워드로 시작하고 결과 목록이 없는 경우, 모호함을 피하기 위해 필요할 때 괄호로 묶어야 한다:

```go
*Point(p)        // *(Point(p))와 같음
(*Point)(p)      // p가 *Point로 변환됨
<-chan int(c)    // <-(chan int(c))와 같음
(<-chan int)(c)  // c가 <-chan int로 변환됨
func()(x)        // 함수 시그니처 func() x
(func())(x)      // x가 func()로 변환됨
(func() int)(x)  // x가 func() int로 변환됨
func() int(x)    // x가 func() int로 변환됨 (모호하지 않음)
```

[상수](/Constants/) 값 `x`가 `T`의 값으로 [표현 가능](/Properties%20of%20types%20and%20values/representability.html)하다면 `x`는 타입 `T`로 변환될 수 있다. 특별한 경우로, 정수 상수 `x`는 비상수 `x`에 적용되는 것과 [동일한 규칙](#conversions-to-and-from-a-string-type)을 사용하여 [string 타입](/Types/string_types.html)으로 명시적으로 변환될 수 있다.

상수를 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)가 아닌 타입으로 변환하면 타입이 있는 상수가 된다.

```go
uint(iota)               // uint 타입의 iota 값
float32(2.718281828)     // float32 타입의 2.718281828
complex128(1)            // complex128 타입의 1.0 + 0.0i
float32(0.49999999)      // float32 타입의 0.5
float64(-1e-1000)        // float64 타입의 0.0
string('x')              // string 타입의 "x"
string(0x266c)           // string 타입의 "♬"
myString("foo" + "bar")  // myString 타입의 "foobar"
string([]byte{'a'})      // 상수가 아님: []byte{'a'}는 상수가 아님
(*int)(nil)              // 상수가 아님: nil은 상수가 아니며, *int는 불리언, 숫자, string 타입이 아님
int(1.2)                 // 허용되지 않음: 1.2는 int로 표현할 수 없음
string(65.0)             // 허용되지 않음: 65.0은 정수 상수가 아님
```

상수를 타입 매개변수로 변환하면 그 타입의 *비상수* 값이 되며, 이 값은 해당 타입 매개변수가 [인스턴스화](/Expressions/instantiations.html)된 타입 인자의 값으로 표현된다. 예를 들어 다음 함수가 주어졌을 때:

```go
func f[P ~float32|~float64]() {
	… P(1.1) …
}
```

변환 `P(1.1)`의 결과는 타입 `P`의 비상수 값이 되며, 값 `1.1`은 `f`에 대한 타입 인자에 따라 `float32` 또는 `float64`로 표현된다. 따라서 `f`가 `float32` 타입으로 인스턴스화되면 식 `P(1.1) + 1.2`의 수치 값은 대응하는 비상수 `float32` 덧셈과 동일한 정밀도로 계산된다.

비상수 값 `x`는 다음 중 어느 하나에 해당하는 경우 타입 `T`로 변환될 수 있다:

- `x`가 `T`에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)한 경우.
- struct 태그를 무시했을 때(아래 참조), `x`의 타입과 `T`가 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)가 아니면서 [동일한](/Properties%20of%20types%20and%20values/type_identity.html) [기저 타입](/Properties%20of%20types%20and%20values/underlying_types.html)을 갖는 경우.
- struct 태그를 무시했을 때(아래 참조), `x`의 타입과 `T`가 [이름 있는 타입(named type)](/Types/)이 아닌 포인터 타입이고, 그 포인터 기본 타입들이 타입 매개변수가 아니면서 동일한 기저 타입을 갖는 경우.
- `x`의 타입과 `T`가 둘 다 정수 또는 부동 소수점 타입인 경우.
- `x`의 타입과 `T`가 둘 다 복소수 타입인 경우.
- `x`가 정수이거나 바이트 슬라이스 또는 룬 슬라이스이고 `T`가 string 타입인 경우.
- `x`가 문자열이고 `T`가 바이트 슬라이스 또는 룬 슬라이스인 경우.
- `x`가 슬라이스이고, `T`가 배열 [[Go 1.20](/Appendix/language_versions.html#go-120)] 또는 배열에 대한 포인터 [[Go 1.17](/Appendix/language_versions.html#go-117)]이며, 슬라이스 타입과 배열 타입이 [동일한](/Properties%20of%20types%20and%20values/type_identity.html) 요소 타입을 갖는 경우.

추가로, `T` 또는 `x`의 타입 `V`가 타입 매개변수인 경우, 다음 조건 중 하나가 적용되면 `x`를 타입 `T`로 변환할 수도 있다:

- `V`와 `T`가 모두 타입 매개변수이고, `V`의 타입 집합에 속한 각 타입의 값을 `T`의 타입 집합에 속한 각 타입으로 변환할 수 있는 경우.
- `V`만 타입 매개변수이고, `V`의 타입 집합에 속한 각 타입의 값을 `T`로 변환할 수 있는 경우.
- `T`만 타입 매개변수이고, `x`를 `T`의 타입 집합에 속한 각 타입으로 변환할 수 있는 경우.

변환을 목적으로 struct 타입의 동일성을 비교할 때 [Struct 태그](/Types/struct_types.html)는 무시된다:

```go
type Person struct {
	Name    string
	Address *struct {
		Street string
		City   string
	}
}

var data *struct {
	Name    string `json:"name"`
	Address *struct {
		Street string `json:"street"`
		City   string `json:"city"`
	} `json:"address"`
}

var person = (*Person)(data)  // 태그를 무시하면 기저 타입이 동일하다
```

숫자 타입 사이의 (비상수) 변환이나 string 타입으로의 변환 및 string 타입으로부터의 변환에는 특정 규칙이 적용된다. 이러한 변환은 `x`의 표현을 변경할 수 있으며 런타임 비용이 발생할 수 있다. 그 밖의 모든 변환은 `x`의 표현이 아니라 타입만 변경한다.

포인터와 정수 사이를 변환하는 언어적 메커니즘은 없다. [`unsafe`](/System%20considerations/package_unsafe.html) 패키지가 제한된 상황에서 이 기능을 구현한다.

## [숫자 타입 사이의 변환](#conversions-between-numeric-types)

비상수 숫자 값의 변환에는 다음 규칙이 적용된다:

1. [정수 타입](/Types/numeric_types.html) 사이에서 변환할 때, 값이 부호 있는 정수이면 암묵적인 무한 정밀도로 부호 확장(sign extended)되고, 그렇지 않으면 0 확장(zero extended)된다. 그런 다음 결과 타입의 크기에 맞게 잘린다(truncated). 예를 들어 `v := uint16(0x10F0)`이면 `uint32(int8(v)) == 0xFFFFFFF0`이다. 변환은 항상 유효한 값을 생성하며 오버플로우 표시는 없다.
2. [부동 소수점 수](/Types/numeric_types.html)를 정수로 변환할 때 소수 부분은 버려진다(0을 향해 버림).
3. 정수나 부동 소수점 수를 부동 소수점 타입으로 변환하거나, [복소수](/Types/numeric_types.html)를 다른 복소수 타입으로 변환할 때, 결괏값은 대상 타입이 지정한 정밀도로 반올림된다. 예를 들어 `float32` 타입 변수 `x`의 값은 IEEE 754 32비트 수를 초과하는 추가 정밀도를 사용하여 저장될 수 있지만, `float32(x)`는 `x`의 값을 32비트 정밀도로 반올림한 결과를 나타낸다. 마찬가지로 `x + 0.1`은 32비트보다 큰 정밀도를 사용할 수 있지만 `float32(x + 0.1)`은 그렇지 않다.

부동 소수점 또는 복소수 값이 관여하는 모든 비상수 변환에서 결과 타입이 그 값을 표현할 수 없더라도 변환은 성공하지만 결괏값은 구현에 따라 달라진다.

## [string 타입으로의 변환과 string 타입으로부터의 변환](#conversions-to-and-from-a-string-type)

1. 바이트 슬라이스를 string 타입으로 변환하면 슬라이스의 요소를 연속적인 바이트로 갖는 문자열이 생성된다.

   ```go
   string([]byte{'h', 'e', 'l', 'l', '\xc3', '\xb8'})   // "hellø"
   string([]byte{})                                     // ""
   string([]byte(nil))                                  // ""

   type bytes []byte
   string(bytes{'h', 'e', 'l', 'l', '\xc3', '\xb8'})    // "hellø"

   type myByte byte
   string([]myByte{'w', 'o', 'r', 'l', 'd', '!'})       // "world!"
   myString([]myByte{'\xf0', '\x9f', '\x8c', '\x8d'})   // "🌍"
   ```
2. 룬 슬라이스를 string 타입으로 변환하면 개별 룬 값을 문자열로 변환하여 연결한 문자열이 생성된다.

   ```go
   string([]rune{0x767d, 0x9d6c, 0x7fd4})   // "\u767d\u9d6c\u7fd4" == "白鵬翔"
   string([]rune{})                         // ""
   string([]rune(nil))                      // ""

   type runes []rune
   string(runes{0x767d, 0x9d6c, 0x7fd4})    // "\u767d\u9d6c\u7fd4" == "白鵬翔"

   type myRune rune
   string([]myRune{0x266b, 0x266c})         // "\u266b\u266c" == "♫♬"
   myString([]myRune{0x1f30e})              // "\U0001f30e" == "🌎"
   ```
3. string 타입의 값을 바이트 슬라이스 타입으로 변환하면 문자열의 바이트를 연속적인 요소로 갖는 nil이 아닌 슬라이스가 생성된다. 결과 슬라이스의 [용량](/Built-in%20functions/length_and_capacity.html)은 구현에 따라 다르며 슬라이스 길이보다 클 수 있다.

   ```go
   []byte("hellø")             // []byte{'h', 'e', 'l', 'l', '\xc3', '\xb8'}
   []byte("")                  // []byte{}

   bytes("hellø")              // []byte{'h', 'e', 'l', 'l', '\xc3', '\xb8'}

   []myByte("world!")          // []myByte{'w', 'o', 'r', 'l', 'd', '!'}
   []myByte(myString("🌏"))    // []myByte{'\xf0', '\x9f', '\x8c', '\x8f'}
   ```
4. string 타입의 값을 룬 슬라이스 타입으로 변환하면 문자열의 개별 유니코드 코드 포인트를 포함하는 슬라이스가 생성된다. 결과 슬라이스의 [용량](/Built-in%20functions/length_and_capacity.html)은 구현에 따라 다르며 슬라이스 길이보다 클 수 있다.

   ```go
   []rune(myString("白鵬翔"))   // []rune{0x767d, 0x9d6c, 0x7fd4}
   []rune("")                  // []rune{}

   runes("白鵬翔")              // []rune{0x767d, 0x9d6c, 0x7fd4}

   []myRune("♫♬")              // []myRune{0x266b, 0x266c}
   []myRune(myString("🌐"))    // []myRune{0x1f310}
   ```
5. 마지막으로 역사적인 이유로 정수 값을 string 타입으로 변환할 수 있다. 이 형태의 변환은 주어진 정수 값을 가진 유니코드 코드 포인트의 (경우에 따라 멀티바이트인) UTF-8 표현을 포함하는 문자열을 생성한다. 유효한 유니코드 코드 포인트 범위 밖의 값은 `"\uFFFD"`로 변환된다.

   ```go
   string('a')          // "a"
   string(65)           // "A"
   string('\xf8')       // "\u00f8" == "ø" == "\xc3\xb8"
   string(-1)           // "\ufffd" == "\xef\xbf\xbd"

   type myString string
   myString('\u65e5')   // "\u65e5" == "日" == "\xe6\x97\xa5"
   ```

   참고: 이러한 형태의 변환은 결국 언어에서 제거될 수 있다. [`go vet`](https://go.dev/pkg/cmd/vet) 도구는 특정 정수-문자열 변환을 잠재적 오류로 표시한다. 대신 [`utf8.AppendRune`](https://go.dev/pkg/unicode/utf8#AppendRune)이나 [`utf8.EncodeRune`](https://go.dev/pkg/unicode/utf8#EncodeRune) 같은 라이브러리 함수를 사용해야 한다.

## [슬라이스에서 배열 또는 배열 포인터로의 변환](#conversions-from-slice-to-array-or-array-pointer)

슬라이스를 배열로 변환하면 슬라이스의 기저 배열(underlying array)의 요소를 포함하는 배열이 생성된다. 마찬가지로 슬라이스를 배열 포인터로 변환하면 슬라이스의 기저 배열을 가리키는 포인터가 생성된다. 두 경우 모두 슬라이스의 [길이](/Built-in%20functions/length_and_capacity.html)가 배열의 길이보다 작으면 [런타임 패닉](/Run-time%20panics/)이 발생한다.

```go
s := make([]byte, 2, 4)

a0 := [0]byte(s)
a1 := [1]byte(s[1:])     // a1[0] == s[1]
a2 := [2]byte(s)         // a2[0] == s[0]
a4 := [4]byte(s)         // 패닉: len([4]byte) > len(s)

s0 := (*[0]byte)(s)      // s0 != nil
s1 := (*[1]byte)(s[1:])  // &s1[0] == &s[1]
s2 := (*[2]byte)(s)      // &s2[0] == &s[0]
s4 := (*[4]byte)(s)      // 패닉: len([4]byte) > len(s)

var t []string
t0 := [0]string(t)       // nil 슬라이스 t에 대해 유효함
t1 := (*[0]string)(t)    // t1 == nil
t2 := (*[1]string)(t)    // 패닉: len([1]string) > len(t)

u := make([]byte, 0)
u0 := (*[0]byte)(u)      // u0 != nil
```
