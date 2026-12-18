# [Array types](#array-types)

An array is a numbered sequence of elements of a single type, called the element type. The number of elements is called the length of the array and is never negative.

<pre class="ebnf">
<a id="ArrayType">ArrayType</a>   = "[" <a href="#ArrayLength">ArrayLength</a> "]" <a href="#ElementType">ElementType</a> .
<a id="ArrayLength">ArrayLength</a> = <a href="/Expressions/operators.html#Expression">Expression</a> .
<a id="ElementType">ElementType</a> = <a href="/Types/#Type">Type</a> .
</pre>

The length is part of the array's type; it must evaluate to a non-negative [constant](/Constants/) [representable](/Properties%20of%20types%20and%20values/representability.html) by a value of type `int`. The length of array `a` can be discovered using the built-in function [`len`](/Built-in%20functions/length_and_capacity.html). The elements can be addressed by integer [indices](/Expressions/index_expressions.html) 0 through `len(a)-1`. Array types are always one-dimensional but may be composed to form multi-dimensional types.

```go
[32]byte
[2*N] struct { x, y int32 }
[1000]*float64
[3][5]int
[2][2][2]float64  // same as [2]([2]([2]float64))
```

An array type `T` may not have an element of type `T`, or of a type containing `T` as a component, directly or indirectly, if those containing types are only array or struct types.

```go
// invalid array types
type (
	T1 [10]T1                 // element type of T1 is T1
	T2 [10]struct{ f T2 }     // T2 contains T2 as component of a struct
	T3 [10]T4                 // T3 contains T3 as component of a struct in T4
	T4 struct{ f T3 }         // T4 contains T4 as component of array T3 in a struct
)

// valid array types
type (
	T5 [10]*T5                // T5 contains T5 as component of a pointer
	T6 [10]func() T6          // T6 contains T6 as component of a function type
	T7 [10]struct{ f []T7 }   // T7 contains T7 as component of a slice in a struct
)
```
