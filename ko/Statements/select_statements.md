# [select 문](#select-statements)

"select" 문은 가능한 [송신](/Statements/send_statements.html) 또는 [수신](/Expressions/receive_operator.html) 연산들의 집합 중에서 어느 연산을 진행할지 선택한다. 이는 ["switch"](/Statements/switch_statements.html) 문과 비슷하지만, 모든 케이스가 통신 연산을 가리킨다는 점이 다르다.

<pre class="ebnf">
<a id="SelectStmt">SelectStmt</a> = "select" "{" { <a href="#CommClause">CommClause</a> } "}" .
<a id="CommClause">CommClause</a> = <a href="#CommCase">CommCase</a> ":" <a href="/Blocks/#StatementList">StatementList</a> .
<a id="CommCase">CommCase</a>   = "case" ( <a href="/Statements/send_statements.html#SendStmt">SendStmt</a> | <a href="#RecvStmt">RecvStmt</a> ) | "default" .
<a id="RecvStmt">RecvStmt</a>   = [ <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> "=" | <a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> ":=" ] <a href="#RecvExpr">RecvExpr</a> .
<a id="RecvExpr">RecvExpr</a>   = <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

RecvStmt가 있는 케이스는 RecvExpr의 결과를 하나 또는 두 개의 변수에 할당할 수 있으며, 이 변수들은 [짧은 변수 선언](/Declarations%20and%20scope/short_variable_declarations.html)을 사용해 선언될 수 있다. RecvExpr는 (괄호로 묶일 수 있는) 수신 연산이어야 한다. default 케이스는 최대 하나만 있을 수 있으며 케이스 목록의 어디에나 나타날 수 있다.

"select" 문의 실행은 여러 단계로 진행된다:

1. 문 안의 모든 케이스에 대해, "select" 문에 진입할 때 수신 연산의 채널 피연산자와 송신 문의 채널 및 우변 식이 소스 순서대로 정확히 한 번씩 평가된다. 그 결과로 수신하거나 송신할 채널의 집합과 송신할 해당 값들이 얻어진다. 이 평가에서 발생하는 모든 부수 효과는 어떤 통신 연산이 진행되도록 선택되는지(혹은 선택되지 않는지)와 무관하게 일어난다. 짧은 변수 선언이나 할당을 포함하는 RecvStmt의 좌변 식들은 아직 평가되지 않는다.
2. 하나 이상의 통신이 진행될 수 있다면, 진행 가능한 통신 중 하나가 균등 의사 난수 선택을 통해 선택된다. 그렇지 않고 default 케이스가 있다면 그 케이스가 선택된다. default 케이스가 없다면, 적어도 하나의 통신이 진행될 수 있을 때까지 "select" 문은 블록된다.
3. 선택된 케이스가 default 케이스가 아니라면, 해당하는 통신 연산이 실행된다.
4. 선택된 케이스가 짧은 변수 선언이나 할당을 포함하는 RecvStmt라면, 좌변 식이 평가되고 수신된 값(또는 값들)이 할당된다.
5. 선택된 케이스의 문 목록이 실행된다.

`nil` 채널에서의 통신은 결코 진행될 수 없으므로, `nil` 채널만 있고 default 케이스가 없는 select는 영원히 블록된다.

```go
var a []int
var c, c1, c2, c3, c4 chan int
var i1, i2 int
select {
case i1 = <-c1:
	print("received ", i1, " from c1\n")
case c2 <- i2:
	print("sent ", i2, " to c2\n")
case i3, ok := (<-c3):  // 다음과 같음: i3, ok := <-c3
	if ok {
		print("received ", i3, " from c3\n")
	} else {
		print("c3 is closed\n")
	}
case a[f()] = <-c4:
	// 다음과 같음:
	// case t := <-c4
	//	a[f()] = t
default:
	print("no communication\n")
}

for {  // 무작위 비트 시퀀스를 c로 전송한다
	select {
	case c <- 0:  // 주의: 문이 없고, fallthrough도 없으며, 케이스를 묶지도 않는다
	case c <- 1:
	}
}

select {}  // 영원히 블록한다
```
