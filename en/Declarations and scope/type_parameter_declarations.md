# [Type parameter declarations](#type-parameter-declarations)

A type parameter list declares the *type parameters* of a generic function, method, or type declaration. The type parameter list looks like an ordinary [function parameter list](/Types/function_types.html) except that the type parameter names must all be present and the list is enclosed in square brackets rather than parentheses [[Go 1.18](/Appendix/language_versions.html#go-118), [Go 1.27](/Appendix/language_versions.html#go-127)].

<pre class="ebnf">
<a id="TypeParameters">TypeParameters</a> = "[" <a href="#TypeParamList">TypeParamList</a> [ "," ] "]" .
<a id="TypeParamList">TypeParamList</a>  = <a href="#TypeParamDecl">TypeParamDecl</a> { "," <a href="#TypeParamDecl">TypeParamDecl</a> } .
<a id="TypeParamDecl">TypeParamDecl</a>  = <a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> <a href="#TypeConstraint">TypeConstraint</a> .
</pre>

All non-blank names in the list must be unique. Each name declares a type parameter, which is a new and different [named type](/Types/) that acts as a placeholder for an (as of yet) unknown type in the declaration. The type parameter is replaced with a *type argument* upon [instantiation](/Expressions/instantiations.html) of the generic function, method, or type.

```go
[P any]
[S interface{ ~[]byte|string }]
[S ~[]E, E any]
[P Constraint[int]]
[_ any]
```

Just as each ordinary function parameter has a parameter type, each type parameter has a corresponding (meta-)type which is called its [*type constraint*](#type-constraints).

A parsing ambiguity arises when the type parameter list for a generic type declares a single type parameter `P` with a constraint `C` such that the text `P C` forms a valid expression:

```go
type T[P *C] …
type T[P (C)] …
type T[P *C|Q] …
…
```

In these rare cases, the type parameter list is indistinguishable from an expression and the type declaration is parsed as an array type declaration. To resolve the ambiguity, embed the constraint in an [interface](/Types/interface_types.html) or use a trailing comma:

```go
type T[P interface{*C}] …
type T[P *C,] …
```

Type parameters may also be declared by the receiver specification of a [method declaration](/Declarations%20and%20scope/method_declarations.html) associated with a generic type.

## [Type constraints](#type-constraints)

A *type constraint* is an [interface](/Types/interface_types.html) that defines the set of permissible type arguments for the respective type parameter and controls the operations supported by values of that type parameter [[Go 1.18](/Appendix/language_versions.html#go-118)].

<pre class="ebnf">
<a id="TypeConstraint">TypeConstraint</a> = <a href="/Types/interface_types.html#TypeElem">TypeElem</a> .
</pre>

If the constraint is an interface literal of the form `interface{E}` where `E` is an embedded [type element](/Types/interface_types.html) (not a method), in a type parameter list the enclosing `interface{ … }` may be omitted for convenience:

```go
[T []P]                      // = [T interface{[]P}]
[T ~int]                     // = [T interface{~int}]
[T int|string]               // = [T interface{int|string}]
type Constraint ~int         // illegal: ~int is not in a type parameter list
```

The [predeclared](/Declarations%20and%20scope/predeclared_identifiers.html) [interface type](/Types/interface_types.html) `comparable` denotes the set of all non-interface types that are [strictly comparable](/Expressions/comparison_operators.html) [[Go 1.18](/Appendix/language_versions.html#go-118)].

Even though interfaces that are not type parameters are [comparable](/Expressions/comparison_operators.html), they are not strictly comparable and therefore they do not implement `comparable`. However, they [satisfy](#satisfying-a-type-constraint) `comparable`.

```go
int                          // implements comparable (int is strictly comparable)
[]byte                       // does not implement comparable (slices cannot be compared)
interface{}                  // does not implement comparable (see above)
interface{ ~int | ~string }  // type parameter only: implements comparable (int, string types are strictly comparable)
interface{ comparable }      // type parameter only: implements comparable (comparable implements itself)
interface{ ~int | ~[]byte }  // type parameter only: does not implement comparable (slices are not comparable)
interface{ ~struct{ any } }  // type parameter only: does not implement comparable (field any is not strictly comparable)
```

The `comparable` interface and interfaces that (directly or indirectly) embed `comparable` may only be used as type constraints. They cannot be the types of values or variables, or components of other, non-interface types.

## [Satisfying a type constraint](#satisfying-a-type-constraint)

A type argument `T`*satisfies* a type constraint `C` if `T` is an element of the type set defined by `C`; in other words, if `T` [implements](/Types/interface_types.html#implementing-an-interface) `C`. As an exception, a [strictly comparable](/Expressions/comparison_operators.html) type constraint may also be satisfied by a [comparable](/Expressions/comparison_operators.html) (not necessarily strictly comparable) type argument [[Go 1.20](/Appendix/language_versions.html#go-120)]. More precisely:

A type T *satisfies* a constraint `C` if

- `T` [implements](/Types/interface_types.html#implementing-an-interface) `C`; or
- `C` can be written in the form `interface{ comparable; E }`, where `E` is a [basic interface](/Types/interface_types.html#basic-interfaces) and `T` is [comparable](/Expressions/comparison_operators.html) and implements `E`.

```go
type argument      type constraint                // constraint satisfaction

int                interface{ ~int }              // satisfied: int implements interface{ ~int }
string             comparable                     // satisfied: string implements comparable (string is strictly comparable)
[]byte             comparable                     // not satisfied: slices are not comparable
any                interface{ comparable; int }   // not satisfied: any does not implement interface{ int }
any                comparable                     // satisfied: any is comparable and implements the basic interface any
struct{f any}      comparable                     // satisfied: struct{f any} is comparable and implements the basic interface any
any                interface{ comparable; m() }   // not satisfied: any does not implement the basic interface interface{ m() }
interface{ m() }   interface{ comparable; m() }   // satisfied: interface{ m() } is comparable and implements the basic interface interface{ m() }
```

Because of the exception in the constraint satisfaction rule, comparing operands of type parameter type may panic at run-time (even though comparable type parameters are always strictly comparable).
