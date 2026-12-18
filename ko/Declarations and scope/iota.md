# [Iota](#iota)

[상수 선언](/Declarations%20and%20scope/constant_declarations.html) 내에서 미리 선언된 식별자 `iota`는 연속적인 타입 없는 정수 [상수](/Constants/)를 나타낸다. 그 값은 해당 상수 선언에서 각 [ConstSpec](/Declarations%20and%20scope/constant_declarations.html#ConstSpec)의 0부터 시작하는 인덱스이다. 이를 이용해 서로 관련된 상수들의 집합을 구성할 수 있다:

```go
const (
	c0 = iota  // c0 == 0
	c1 = iota  // c1 == 1
	c2 = iota  // c2 == 2
)

const (
	a = 1 << iota  // a == 1  (iota == 0)
	b = 1 << iota  // b == 2  (iota == 1)
	c = 3          // c == 3  (iota == 2, 사용되지 않음)
	d = 1 << iota  // d == 8  (iota == 3)
)

const (
	u         = iota * 42  // u == 0     (타입 없는 정수 상수)
	v float64 = iota * 42  // v == 42.0  (float64 상수)
	w         = iota * 42  // w == 84    (타입 없는 정수 상수)
)

const x = iota  // x == 0
const y = iota  // y == 0
```

정의에 따라 같은 ConstSpec 내에서 `iota`를 여러 번 사용하더라도 모두 같은 값을 갖는다:

```go
const (
	bit0, mask0 = 1 << iota, 1<<iota - 1  // bit0 == 1, mask0 == 0  (iota == 0)
	bit1, mask1                           // bit1 == 2, mask1 == 1  (iota == 1)
	_, _                                  //                        (iota == 2, 사용되지 않음)
	bit3, mask3                           // bit3 == 8, mask3 == 7  (iota == 3)
)
```

이 마지막 예제는 마지막 비어 있지 않은 식 목록의 [암묵적 반복](/Declarations%20and%20scope/constant_declarations.html)을 활용한 것이다.
