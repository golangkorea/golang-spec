# [패키지 예제](#an-example-package)

다음은 동시적 소수 체(concurrent prime sieve)를 구현한 완전한 Go 패키지이다.

```go
package main

import "fmt"

// 수열 2, 3, 4, …를 채널 'ch'로 송신한다.
func generate(ch chan<- int) {
	for i := 2; ; i++ {
		ch <- i  // 'i'를 채널 'ch'로 송신한다.
	}
}

// 채널 'src'에서 채널 'dst'로 값들을 복사하되,
// 'prime'으로 나누어떨어지는 값은 제거한다.
func filter(src <-chan int, dst chan<- int, prime int) {
	for i := range src {  // 'src'로부터 수신한 값들을 순회한다.
		if i%prime != 0 {
			dst <- i  // 'i'를 채널 'dst'로 송신한다.
		}
	}
}

// 소수 체: 필터 프로세스들을 데이지 체인(daisy-chain)으로 연결한다.
func sieve() {
	ch := make(chan int)  // 새 채널을 생성한다.
	go generate(ch)       // generate()를 서브프로세스로 시작한다.
	for {
		prime := <-ch
		fmt.Print(prime, "\n")
		ch1 := make(chan int)
		go filter(ch, ch1, prime)
		ch = ch1
	}
}

func main() {
	sieve()
}
```
