# [For statements](#for-statements)

A "for" statement specifies repeated execution of a block. There are three forms: The iteration may be controlled by a single condition, a "for" clause, or a "range" clause.

<pre class="ebnf">
<a id="ForStmt">ForStmt</a>   = "for" [ <a href="#Condition">Condition</a> | <a href="#ForClause">ForClause</a> | <a href="#RangeClause">RangeClause</a> ] <a href="/Blocks/#Block">Block</a> .
<a id="Condition">Condition</a> = <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

## [For statements with single condition](#for-statements-with-single-condition)

In its simplest form, a "for" statement specifies the repeated execution of a block as long as a boolean condition evaluates to true. The condition is evaluated before each iteration. If the condition is absent, it is equivalent to the boolean value `true`.

```go
for a < b {
	a *= 2
}
```

## [For statements with for clause](#for-statements-with-for-clause)

A "for" statement with a ForClause is also controlled by its condition, but additionally it may specify an *init* and a *post* statement, such as an assignment, an increment or decrement statement. The init statement may be a [short variable declaration](/Declarations%20and%20scope/short_variable_declarations.html), but the post statement must not.

<pre class="ebnf">
<a id="ForClause">ForClause</a> = [ <a href="#InitStmt">InitStmt</a> ] ";" [ <a href="#Condition">Condition</a> ] ";" [ <a href="#PostStmt">PostStmt</a> ] .
<a id="InitStmt">InitStmt</a>  = <a href="/Statements/#SimpleStmt">SimpleStmt</a> .
<a id="PostStmt">PostStmt</a>  = <a href="/Statements/#SimpleStmt">SimpleStmt</a> .
</pre>

```go
for i := 0; i < 10; i++ {
	f(i)
}
```

If non-empty, the init statement is executed once before evaluating the condition for the first iteration; the post statement is executed after each execution of the block (and only if the block was executed). Any element of the ForClause may be empty but the [semicolons](/Lexical%20elements/semicolons.html) are required unless there is only a condition. If the condition is absent, it is equivalent to the boolean value `true`.

```go
for cond { S() }    is the same as    for ; cond ; { S() }
for      { S() }    is the same as    for true     { S() }
```

Each iteration has its own separate declared variable (or variables) [[Go 1.22](/Appendix/language_versions.html#go-122)]. The variable used by the first iteration is declared by the init statement. The variable used by each subsequent iteration is declared implicitly before executing the post statement and initialized to the value of the previous iteration's variable at that moment.

```go
var prints []func()
for i := 0; i < 5; i++ {
	prints = append(prints, func() { println(i) })
	i++
}
for _, p := range prints {
	p()
}
```

prints

```go
1
3
5
```

Prior to [[Go 1.22](/Appendix/language_versions.html#go-122)], iterations share one set of variables instead of having their own separate variables. In that case, the example above prints

```go
6
6
6
```

## [For statements with range clause](#for-statements-with-range-clause)

A "for" statement with a "range" clause iterates through all entries of an array, slice, string or map, values received on a channel, integer values from zero to an upper limit [[Go 1.22](/Appendix/language_versions.html#go-122)], or values passed to an iterator function's yield function [[Go 1.23](/Appendix/language_versions.html#go-123)]. For each entry it assigns *iteration values* to corresponding *iteration variables* if present and then executes the block.

<pre class="ebnf">
<a id="RangeClause">RangeClause</a> = [ <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> "=" | <a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> ":=" ] "range" <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

The expression on the right in the "range" clause is called the *range expression*, which may be an array, pointer to an array, slice, string, map, channel permitting [receive operations](/Expressions/receive_operator.html), an integer, or a function with specific signature (see below). As with an assignment, if present the operands on the left must be [addressable](/Expressions/address_operators.html) or map index expressions; they denote the iteration variables. If the range expression is a function, the maximum number of iteration variables depends on the function signature. If the range expression is a channel or integer, at most one iteration variable is permitted; otherwise there may be up to two. If the last iteration variable is the [blank identifier](/Declarations%20and%20scope/blank_identifier.html), the range clause is equivalent to the same clause without that identifier.

The range expression `x` is evaluated before beginning the loop, with one exception: if at most one iteration variable is present and `x` or [`len(x)`](/Built-in%20functions/length_and_capacity.html) is [constant](/Constants/), the range expression is not evaluated.

Function calls on the left are evaluated once per iteration. For each iteration, iteration values are produced as follows if the respective iteration variables are present:

<pre class="grammar">
Range expression                                       1st value                2nd value

array or slice      a  [n]E, *[n]E, or []E             index    i  int          a[i]       E
string              s  string type                     index    i  int          see below  rune
map                 m  map[K]V                         key      k  K            m[k]       V
channel             c  chan E, &lt;-chan E                element  e  E
integer value       n  integer type, or untyped int    value    i  see below
function, 0 values  f  func(yield func() bool)
function, 1 value   f  func(yield func(V) bool)        value    v  V                               yield cannot be variadic
function, 2 values  f  func(yield func(K, V) bool)     key      k  K            v          V       yield cannot be variadic
</pre>

1. For an array, pointer to array, or slice value `a`, the index iteration values are produced in increasing order, starting at element index 0. If at most one iteration variable is present, the range loop produces iteration values from 0 up to `len(a)-1` and does not index into the array or slice itself. For a `nil` slice, the number of iterations is 0.
2. For a string value, the "range" clause iterates over the Unicode code points in the string starting at byte index 0. On successive iterations, the index value will be the index of the first byte of successive UTF-8-encoded code points in the string, and the second value, of type `rune`, will be the value of the corresponding code point. If the iteration encounters an invalid UTF-8 sequence, the second value will be `0xFFFD`, the Unicode replacement character, and the next iteration will advance a single byte in the string.
3. The iteration order over maps is not specified and is not guaranteed to be the same from one iteration to the next. If a map entry that has not yet been reached is removed during iteration, the corresponding iteration value will not be produced. If a map entry is created during iteration, that entry may be produced during the iteration or may be skipped. The choice may vary for each entry created and from one iteration to the next. If the map is `nil`, the number of iterations is 0.
4. For channels, the iteration values produced are the successive values sent on the channel until the channel is [closed](/Built-in%20functions/close.html). If the channel is `nil`, the range expression blocks forever.
5. For an integer value `n`, where `n` is of [integer type](/Types/numeric_types.html) or an untyped [integer constant](/Constants/), the iteration values 0 through `n-1` are produced in increasing order. If `n` is of integer type, the iteration values have that same type. Otherwise, the type of `n` is determined as if it were assigned to the iteration variable. Specifically: if the iteration variable is preexisting, the type of the iteration values is the type of the iteration variable, which must be of integer type. Otherwise, if the iteration variable is declared by the "range" clause or is absent, the type of the iteration values is the [default type](/Constants/) for `n`. If `n` <= 0, the loop does not run any iterations.
6. For a function `f`, the iteration proceeds by calling `f` with a new, synthesized `yield` function as its argument. If `yield` is called before `f` returns, the arguments to `yield` become the iteration values for executing the loop body once. After each successive loop iteration, `yield` returns true and may be called again to continue the loop. As long as the loop body does not terminate, the "range" clause will continue to generate iteration values this way for each `yield` call until `f` returns. If the loop body terminates (such as by a `break` statement), `yield` returns false and must not be called again.

If the type of the range expression is a [type parameter](/Declarations%20and%20scope/type_parameter_declarations.html), all types in its type set must have the same underlying type and the range expression must be valid for that type, or, if the type set contains channel types, it must only contain channel types with identical element types, and all channel types must permit receive operations.

The iteration variables may be declared by the "range" clause using a form of [short variable declaration](/Declarations%20and%20scope/short_variable_declarations.html) (`:=`). In this case their [scope](/Declarations%20and%20scope/) is the block of the "for" statement and each iteration has its own new variables [[Go 1.22](/Appendix/language_versions.html#go-122)] (see also ["for" statements with a ForClause](#for-statements-with-for-clause)). The variables have the types of their respective iteration values.

If the iteration variables are not explicitly declared by the "range" clause, they must be preexisting. In this case, the iteration values are assigned to the respective variables as in an [assignment statement](/Statements/assignment_statements.html).

```go
var testdata *struct {
	a *[7]int
}
for i, _ := range testdata.a {
	// testdata.a is never evaluated; len(testdata.a) is constant
	// i ranges from 0 to 6
	f(i)
}

var a [10]string
for i, s := range a {
	// type of i is int
	// type of s is string
	// s == a[i]
	g(i, s)
}

var key string
var val interface{}  // element type of m is assignable to val
m := map[string]int{"mon":0, "tue":1, "wed":2, "thu":3, "fri":4, "sat":5, "sun":6}
for key, val = range m {
	h(key, val)
}
// key == last map key encountered in iteration
// val == map[key]

var ch chan Work = producer()
for w := range ch {
	doWork(w)
}

// empty a channel
for range ch {}

// call f(0), f(1), ... f(9)
for i := range 10 {
	// type of i is int (default type for untyped constant 10)
	f(i)
}

// invalid: 256 cannot be assigned to uint8
var u uint8
for u = range 256 {
}

// invalid: 1e3 is a floating-point constant
for range 1e3 {
}

// fibo generates the Fibonacci sequence
fibo := func(yield func(x int) bool) {
	f0, f1 := 0, 1
	for yield(f0) {
		f0, f1 = f1, f0+f1
	}
}

// print the Fibonacci numbers below 1000:
for x := range fibo {
	if x >= 1000 {
		break
	}
	fmt.Printf("%d ", x)
}
// output: 0 1 1 2 3 5 8 13 21 34 55 89 144 233 377 610 987

// iteration support for a recursive tree data structure
type Tree[K cmp.Ordered, V any] struct {
	left, right *Tree[K, V]
	key         K
	value       V
}

func (t *Tree[K, V]) walk(yield func(key K, val V) bool) bool {
	return t == nil || t.left.walk(yield) && yield(t.key, t.value) && t.right.walk(yield)
}

func (t *Tree[K, V]) Walk(yield func(key K, val V) bool) {
	t.walk(yield)
}

// walk tree t in-order
var t Tree[string, int]
for k, v := range t.Walk {
	// process k, v
}

// xor returns the xor-ed bytes of S
func xor[S ~[]byte](s S) byte {
	var r byte
	for _, b := range s {
		r ^= b
	}
	return r
}
```
