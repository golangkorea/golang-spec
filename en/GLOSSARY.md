## alignment
Memory alignment rules specifying the address boundary required for variables and struct fields in memory.

## approximation element (~T)
A type term of the form `~T` in a type constraint matching all types whose underlying type is `T`.

## argument
An actual value or type passed in a function/method call or generic instantiation.

## assignability
The rules governing whether a value of one type may be assigned to a variable of another type.

## assignment
An operation or statement that stores a value into a variable.

## base type
The element or pointee type underlying a derived type such as a pointer `*T`.

## basic interface
An interface whose type set can be defined entirely by a list of methods (and embedded basic interfaces).

## blank identifier
The anonymous placeholder identifier `_` which introduces no binding.

## block
A possibly empty sequence of declarations and statements within matching brace brackets `{ ... }`, or an implicit lexical scope defined by the spec.

## bootstrapping
The minimal built-in functions (`print`, `println`) provided by current implementations for low-level debugging without importing other packages.

## built-in function
A predeclared function such as `len`, `cap`, `append`, `new`, `make`, `clear`, `min`, or `max` available without importing a package.

## character
An individual Unicode code point represented in Go source code.

## code point
A numeric value assigned to a character in the Unicode standard. https://www.unicode.org/glossary/index.html

## comparable
The predeclared interface representing the set of all non-interface types that are strictly comparable and all interface types that support `==` and `!=`.

## composite type
A type constructed from other types: array, struct, pointer, function, interface, slice, map, or channel types.

## declaration
A construct that binds an identifier to a constant, type, type parameter, variable, function, method, or package.

## dynamic type
The concrete type of the value currently stored in a variable of interface type at run time.

## equality operators
The comparison operators `==` and `!=`.

## exported identifier
An identifier beginning with a Unicode upper case letter, making it accessible from other packages.

## expression
A syntactic construct that specifies the computation of a value by applying operators and functions to operands.

## function body
The block of statements executed when a function or method is called.

## general interface
An interface containing type elements (`T`, `~T`, `T1 | T2`) rather than only methods, typically used as a type constraint.

## generic function / generic type
A function or type declaration with a non-empty type parameter list that can be instantiated with type arguments.

## identifier
A name given to program entities such as variables, types, functions, and packages.

## illegal
Invalid according to the Go language specification (rejected by the compiler).

## instantiation
The process of substituting type arguments for the type parameters of a generic function or generic type.

## iterator
A function passed to a `range` clause that yields 0, 1, or 2 values per step to a callback function (`yield`).

## key type
The type `K` of keys in a map type `map[K]V`.

## label
An identifier prefixing a statement, targeted by `break`, `continue`, or `goto` statements.

## literal
A fixed value written directly in source code (numeric, rune, string, composite, or function literal).

## method
A function declared with a receiver parameter bound to a specific type.

## operand
An elementary value in an expression (a literal, identifier, or parenthesized expression).

## parameter
A variable or type variable declared in the signature or type parameter list of a function, method, or type.

## predeclared
Identifiers declared in the universal universe block and available anywhere without explicit declaration or import.

## representability
The rules determining whether a constant value can be represented accurately by a value of a given type.

## run-time panic
A recoverable run-time error condition such as an out-of-bounds slice index or dereferencing a `nil` pointer.

## scope
The extent of source text in which a declared identifier denotes a specific entity.

## signature
The parameter list and result list defining a function's or method's call interface.

## specification
The formal definition of Go's syntax, type system, and execution semantics.

## statement
A syntactic unit controlling execution flow or performing an action.

## static type
The type of a variable or expression known at compile time from its declaration or surrounding expression.

## terminating statement
A statement that guarantees execution does not proceed to the statement immediately following it. https://go.dev/ref/spec#Terminating_statements

## token
The smallest lexical unit of Go source code: identifiers, keywords, operators and punctuation, and literals.

## type
A classification determining a set of values together with operations and methods specific to those values.

## type alias
A declaration (`type A = T`) binding an alias identifier to an existing type without creating a new defined type.

## type argument
A type supplied in a type argument list to instantiate a generic type or function.

## type assertion
An expression `x.(T)` asserting that an interface value `x` is not `nil` and holds a value of type `T`.

## type constraint
An interface defining the permissible type arguments for a type parameter.

## type identity
The rules determining when two types are identical.

## type inference
The automatic deduction of omitted type arguments from function arguments, assignments, and type constraints.

## type parameter
A placeholder type declared in the type parameter list of a generic type, function, or method.

## type set
The set of non-interface types defined by an interface type or type element.

## type unification
The algorithm that solves type equations during type inference by matching left- and right-hand side types.

## underlying type
The fundamental type of a type `T` (itself for predeclared types and type literals, or the underlying type of the type referenced in a type definition).

## union element
A type element `T1 | T2 | ...` whose type set is the union of the type sets of its terms.

## untyped
Constants or `nil` that have not yet been given an explicit Go type.

## zero value
The default value automatically given to a newly allocated variable when no explicit initializer is provided (`false`, `0`, `""`, `nil`, etc.). https://go.dev/ref/spec#The_zero_value
