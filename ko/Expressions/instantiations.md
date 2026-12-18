# [인스턴스화](#instantiations)

제네릭 함수, 메서드 또는 타입은 타입 매개변수를 *타입 인자*로 치환함으로써 *인스턴스화*된다 [[Go 1.18](/Appendix/language_versions.html#go-118)][[Go 1.27](/Appendix/language_versions.html#go-127)]. 인스턴스화는 두 단계로 진행된다:

1. 각 타입 인자는 제네릭 선언에서 대응하는 타입 매개변수를 대체한다. 이 치환은 타입 매개변수 목록 자체와 그 목록 안의 모든 타입을 포함하여 함수 선언 또는 타입 선언 전체에 걸쳐 일어난다.
2. 치환 후 각 타입 인자는 대응하는 타입 매개변수의 (필요한 경우 인스턴스화된) [타입 제약](/Declarations%20and%20scope/type_parameter_declarations.html)을 [만족](/Declarations%20and%20scope/type_parameter_declarations.html#satisfying-a-type-constraint)해야 한다. 그렇지 않으면 인스턴스화는 실패한다.

제네릭 타입, 함수 또는 메서드를 인스턴스화하면 각각 비제네릭 타입, 함수 또는 메서드가 된다.

```go
타입 매개변수 목록       타입 인자           치환 후

[P any]                int               int는 any를 만족함
[S ~[]E, E any]        []int, int        []int는 ~[]int를 만족하고, int는 any를 만족함
[P io.Writer]          string            허용되지 않음: string은 io.Writer를 만족하지 않음
[P comparable]         any               any는 comparable을 만족함(구현하지는 않음)
```

제네릭 함수나 메서드를 사용할 때, 타입 인자는 명시적으로 제공될 수도 있고, 함수가 사용되는 문맥으로부터 부분적으로 또는 완전히 [추론](/Expressions/type_inference.html)될 수도 있다. 추론할 수 있는 경우, 다음 상황에서는 타입 인자 목록을 완전히 생략할 수 있다:

- 일반 인자와 함께 [호출](/Expressions/calls.html)되는 경우,
- 알려진 타입을 가진 변수에 [할당](/Statements/assignment_statements.html)되는 경우,
- 다른 함수의 [인자로 전달](/Expressions/calls.html)되는 경우, 또는
- [결과로 반환](/Statements/return_statements.html)되는 경우.

그 외의 모든 경우에는 (부분적일 수 있는) 타입 인자 목록이 반드시 있어야 한다. 타입 인자 목록이 없거나 부분적인 경우, 누락된 모든 타입 인자는 함수가 사용되는 문맥으로부터 추론 가능해야 한다.

```go
// sum은 인자들의 합(문자열의 경우 연결)을 반환한다.
func sum[T ~int | ~float64 | ~string](x... T) T { … }

x := sum                       // 허용되지 않음: x의 타입을 알 수 없음
intSum := sum[int]             // intSum의 타입은 func(x... int) int
a := intSum(2, 3)              // a의 값은 int 타입의 5
b := sum[float64](2.0, 3)      // b의 값은 float64 타입의 5.0
c := sum(b, -1)                // c의 값은 float64 타입의 4.0

type sumFunc func(x... string) string
var f sumFunc = sum            // var f sumFunc = sum[string]과 같음
f = sum                        // f = sum[string]과 같음
```

부분 타입 인자 목록은 비어 있을 수 없으며, 적어도 첫 번째 인자는 반드시 존재해야 한다. 이 목록은 전체 타입 인자 목록의 접두사(prefix)이며, 나머지 인자들은 추론되도록 남겨 둔다. 대략적으로 말하면, 타입 인자는 "오른쪽에서 왼쪽으로" 생략할 수 있다.

```go
func apply[S ~[]E, E any](s S, f func(E) E) S { … }

f0 := apply[]                  // 허용되지 않음: 타입 인자 목록은 비어 있을 수 없음
f1 := apply[[]int]             // S의 타입 인자는 명시적으로 제공되고, E의 타입 인자는 추론됨
f2 := apply[[]string, string]  // 두 타입 인자가 모두 명시적으로 제공됨

var bytes []byte
r := apply(bytes, func(byte) byte { … })  // 두 타입 인자가 모두 함수 인자들로부터 추론됨
```

제네릭 타입의 경우, 모든 타입 인자를 항상 명시적으로 제공해야 한다.
