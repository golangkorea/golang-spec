# [타입 동일성](#type-identity)

두 타입은 *동일(identical)*하거나("같거나") *다르다(different)*.

[명명된 타입(named type)](/Types/)은 항상 다른 모든 타입과 다르다. 그 밖의 경우, 두 타입의 [기저](/Types/) 타입 리터럴이 구조적으로 동등하다면, 즉 두 타입이 같은 리터럴 구조를 가지고 대응하는 구성 요소들이 동일한 타입을 가진다면 두 타입은 동일하다. 구체적으로 살펴보면 다음과 같다:

- 두 배열 타입은 요소 타입이 동일하고 배열 길이가 같으면 동일하다.
- 두 슬라이스 타입은 요소 타입이 동일하면 동일하다.
- 두 struct 타입은 필드의 순서가 같고, 대응하는 필드 쌍의 이름이 같으며, 타입과 태그가 동일하고, 둘 다 임베드되었거나 둘 다 임베드되지 않은 경우 동일하다. 서로 다른 패키지의 [내보내지 않은](/Declarations%20and%20scope/exported_identifiers.html) 필드 이름은 항상 다르다.
- 두 포인터 타입은 기반 타입(base type)이 동일하면 동일하다.
- 두 함수 타입은 매개변수 개수와 반환값 개수가 같고, 대응하는 매개변수 타입과 반환값 타입이 동일하며, 두 함수가 모두 가변 인자(variadic) 함수이거나 둘 다 아닌 경우 동일하다. 매개변수와 반환값의 이름은 일치하지 않아도 된다.
- 두 interface 타입은 같은 타입 집합을 정의하면 동일하다.
- 두 map 타입은 키 타입과 요소 타입이 동일하면 동일하다.
- 두 채널 타입은 요소 타입이 동일하고 방향(direction)이 같으면 동일하다.
- 두 [인스턴스화된](/Expressions/instantiations.html) 타입은 정의된 타입과 모든 타입 인자가 동일하면 동일하다.

다음 선언들이 주어졌을 때,

```go
type (
	A0 = []string
	A1 = A0
	A2 = struct{ a, b int }
	A3 = int
	A4 = func(A3, float64) *A0
	A5 = func(x int, _ float64) *[]string

	B0 A0
	B1 []string
	B2 struct{ a, b int }
	B3 struct{ a, c int }
	B4 func(int, float64) *B0
	B5 func(x int, y float64) *A1

	C0 = B0
	D0[P1, P2 any] struct{ x P1; y P2 }
	E0 = D0[int, string]
)
```

다음 타입들은 동일하다:

```go
A0, A1 및 []string
A2 및 struct{ a, b int }
A3 및 int
A4, func(int, float64) *[]string 및 A5

B0 및 C0
D0[int, string] 및 E0
[]int 및 []int
struct{ a, b *B5 } 및 struct{ a, b *B5 }
func(x int, y float64) *[]string, func(int, float64) (result *[]string) 및 A5
```

`B0`와 `B1`은 서로 다른 [타입 정의](/Declarations%20and%20scope/type_declarations.html#type-definitions)로 만들어진 새 타입이기 때문에 다르다. `func(int, float64) *B0`과 `func(x int, y float64) *[]string`은 `B0`이 `[]string`과 다르기 때문에 다르며, `P1`과 `P2`는 서로 다른 타입 매개변수이기 때문에 다르다. `D0[int, string]`과 `struct{ x int; y string }`은 전자가 [인스턴스화된](/Expressions/instantiations.html) 정의된 타입인 반면 후자는 타입 리터럴이기 때문에 다르다(하지만 여전히 서로 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)하다).
