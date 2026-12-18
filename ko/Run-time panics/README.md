# [런타임 패닉](#run-time-panics)

배열의 범위를 벗어나 인덱싱하려는 시도와 같은 실행 에러는 구현에 의해 정의된 인터페이스 타입 `runtime.Error`의 값을 인자로 내장 함수 [`panic`](/Built-in%20functions/handling_panics.html)을 호출하는 것과 동등한 *런타임 패닉*을 유발한다. 이 타입은 미리 선언된 인터페이스 타입 [`error`](/Errors/)를 만족한다. 서로 다른 런타임 에러 조건을 나타내는 정확한 에러 값은 명세되지 않는다.

```go
package runtime

type Error interface {
	error
	// 그 밖의 다른 메서드들도 있을 수 있다
}
```
