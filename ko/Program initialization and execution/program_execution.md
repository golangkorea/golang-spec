# [프로그램 실행](#program-execution)

완전한 프로그램은 임포트되지 않은 단일 패키지인 *main 패키지*와 이 패키지가 전이적으로 임포트하는 모든 패키지를 연결(link)하여 만들어진다. main 패키지는 패키지 이름이 `main`이어야 하며, 인자를 받지 않고 값을 반환하지 않는 `main` 함수를 선언해야 한다.

```go
func main() { … }
```

프로그램 실행은 [프로그램을 초기화](/Program%20initialization%20and%20execution/program_initialization.html)한 뒤 `main` 패키지의 `main` 함수를 호출함으로써 시작된다. 이 함수 호출이 반환되면 프로그램이 종료된다. 이때 다른(비-`main`) 고루틴들이 완료되기를 기다리지 않는다.
