# [여러 인자를 ... 매개변수로 전달하기](#passing-arguments-to-parameters)

`f`가 타입 `...T`인 마지막 매개변수 `p`를 갖는 [가변 인자](/Types/function_types.html) 함수라면, `f` 내부에서 `p`의 타입은 타입 `[]T`와 동등하다. `p`에 대한 실제 인자 없이 `f`가 호출되면, `p`에 [전달되는](/Expressions/calls.html) 값은 `nil`이다. 그렇지 않으면, 전달되는 값은 새로운 기저 배열을 가진 `[]T` 타입의 새 슬라이스이며, 이 배열의 연속된 요소들은 모두 `T`에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 하는 실제 인자들이다. 따라서 이 슬라이스의 길이와 용량은 `p`에 바인딩된 인자의 개수이며, 호출 위치마다 다를 수 있다.

다음과 같은 함수와 호출이 주어졌을 때,

```go
func Greeting(prefix string, who ...string)
Greeting("nobody")
Greeting("hello:", "Joe", "Anna", "Eileen")
```

`Greeting` 내부에서 `who`는 첫 번째 호출에서는 `nil` 값을 가지고, 두 번째 호출에서는 `[]string{"Joe", "Anna", "Eileen"}` 값을 가진다.

마지막 인자가 슬라이스 타입 `[]T`에 할당 가능하고 그 뒤에 `...`이 붙어 있다면, 그 인자는 변경 없이 `...T` 매개변수의 값으로 전달된다. 이 경우 새 슬라이스는 생성되지 않는다.

다음과 같은 슬라이스 `s`와 호출이 주어졌을 때,

```go
s := []string{"James", "Jasmine"}
Greeting("goodbye:", s...)
```

`Greeting` 내부에서 `who`는 `s`와 동일한 기저 배열을 공유하며 같은 값을 가진다.
