# [에러](#errors)

미리 선언된 타입 `error`는 다음과 같이 정의된다:

```go
type error interface {
	Error() string
}
```

이는 에러 상태를 표현하기 위한 관례적인 인터페이스이며, `nil` 값은 에러가 없음을 나타낸다. 예를 들어 파일에서 데이터를 읽는 함수는 다음과 같이 선언될 수 있다:

```go
func Read(f *File, b []byte) (n int, err error)
```
