# [Method declarations](#method-declarations)

A method is a [function](/Declarations%20and%20scope/function_declarations.html) with a *receiver*. A method declaration binds an identifier, the *method name*, to a method, and associates the method with the receiver's *base type*.

<pre class="ebnf">
<a id="MethodDecl">MethodDecl</a> = "func" <a href="#Receiver">Receiver</a> <a href="/Types/interface_types.html#MethodName">MethodName</a> [ <a href="/Declarations%20and%20scope/type_parameter_declarations.html#TypeParameters">TypeParameters</a> ] <a href="/Types/function_types.html#Signature">Signature</a> [ <a href="/Declarations%20and%20scope/function_declarations.html#FunctionBody">FunctionBody</a> ] .
<a id="Receiver">Receiver</a>   = <a href="/Types/function_types.html#Parameters">Parameters</a> .
</pre>

The receiver is specified via an extra parameter section preceding the method name. That parameter section must declare a single non-variadic parameter, the receiver. Its type must be a [defined](/Declarations%20and%20scope/type_declarations.html#type-definitions) type `T` or a pointer to a defined type `T`, possibly followed by a list of type parameter names `[P1, P2, …]` enclosed in square brackets. `T` is called the receiver *base type*. A receiver base type cannot be a pointer or interface type and it must be declared in the same package as the method. The method is said to be *bound* to its receiver base type and the method name is visible only within [selectors](/Expressions/selectors.html) for type `T` or `*T`.

A non-[blank](/Declarations%20and%20scope/blank_identifier.html) receiver identifier must be [unique](/Declarations%20and%20scope/uniqueness_of_identifiers.html) in the method signature. If the receiver's value is not referenced inside the body of the method, its identifier may be omitted in the declaration. The same applies in general to parameters of functions and methods.

For a base type, the non-blank names of methods bound to it must be unique. If the base type is a [struct type](/Types/struct_types.html), the non-blank method and field names must be distinct.

Given defined type `Point` the declarations

```go
func (p *Point) Length() float64 {
	return math.Sqrt(p.x * p.x + p.y * p.y)
}

func (p *Point) Scale(factor float64) {
	p.x *= factor
	p.y *= factor
}
```

bind the methods `Length` and `Scale`, with receiver type `*Point`, to the base type `Point`.

If the receiver base type is a [generic type](/Declarations%20and%20scope/type_declarations.html#type-definitions), the receiver specification must declare corresponding type parameters for the method to use. This makes the receiver type parameters available to the method. Syntactically, this type parameter declaration looks like an [instantiation](/Expressions/instantiations.html) of the receiver base type: the type arguments must be identifiers denoting the type parameters being declared, one for each type parameter of the receiver base type. The type parameter names do not need to match their corresponding parameter names in the receiver base type definition, and all non-blank parameter names must be unique in the receiver parameter section and the method signature. The receiver type parameter constraints are implied by the receiver base type definition: corresponding type parameters have corresponding constraints.

```go
type Pair[A, B any] struct {
	a A
	b B
}

func (p Pair[A, B]) Swap() Pair[B, A]  { … }  // receiver declares A, B
func (p Pair[First, _]) First() First  { … }  // receiver declares First, corresponds to A in Pair
```

If the receiver type is denoted by (a pointer to) an [alias](/Declarations%20and%20scope/type_declarations.html#alias-declarations), the alias must not be generic and it must not denote an instantiated generic type, neither directly nor indirectly via another alias, and irrespective of pointer indirections.

```go
type GPoint[P any] = Point
type HPoint        = *GPoint[int]
type IPair         = Pair[int, int]

func (*GPoint[P]) Draw(P)   { … }  // illegal: alias must not be generic
func (HPoint) Draw(P)       { … }  // illegal: alias must not denote instantiated type GPoint[int]
func (*IPair) Second() int  { … }  // illegal: alias must not denote instantiated type Pair[int, int]
```

If the method declaration specifies [type parameters](/Declarations%20and%20scope/type_parameter_declarations.html) (possibly in addition to type parameters declared by the receiver specification), the method name denotes a *generic method* [[Go 1.27](/Appendix/language_versions.html#go-127)]. Like a generic function, a generic method must be [instantiated](/Expressions/instantiations.html) before it can be called or used as a value.

```go
type List[E any] []E

// Apply returns the list obtained from applying f to each element of l.
func (l List[E]) Apply[F any](f func(E) F) List[F] {
	r := make(List[F], len(l))
	for i, x := range l {
		r[i] = f(x)
	}
	return r
}
```
