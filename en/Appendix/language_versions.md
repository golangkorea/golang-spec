# [Language versions](#language-versions)

The [Go 1 compatibility guarantee](https://go.dev/doc/go1compat) ensures that programs written to the Go 1 specification will continue to compile and run correctly, unchanged, over the lifetime of that specification. More generally, as adjustments are made and features added to the language, the compatibility guarantee ensures that a Go program that works with a specific Go language version will continue to work with any subsequent version.

For instance, the ability to use the prefix `0b` for binary integer literals was introduced with Go 1.13, indicated by [[Go 1.13](#go-113)] in the section on [integer literals](/Lexical%20elements/integer_literals.html). Source code containing an integer literal such as `0b1011` will be rejected if the implied or required language version used by the compiler is older than Go 1.13.

The following table describes the minimum language version required for features introduced after Go 1.

## [Go 1.9](#go-19)

- An [alias declaration](/Declarations%20and%20scope/type_declarations.html#alias-declarations) may be used to declare an alias name for a type.

## [Go 1.13](#go-113)

- [Integer literals](/Lexical%20elements/integer_literals.html) may use the prefixes `0b`, `0B`, `0o`, and `0O` for binary, and octal literals, respectively.
- Hexadecimal [floating-point literals](/Lexical%20elements/floating-point_literals.html) may be written using the prefixes `0x` and `0X`.
- The [imaginary suffix](/Lexical%20elements/imaginary_literals.html) `i` may be used with any (binary, decimal, hexadecimal) integer or floating-point literal, not just decimal literals.
- The digits of any number literal may be [separated](/Lexical%20elements/integer_literals.html) (grouped) using underscores `_`.
- The shift count in a [shift operation](/Expressions/operators.html) may be a signed integer type.

## [Go 1.14](#go-114)

- Emdedding a method more than once through different [embedded interfaces](/Types/interface_types.html#embedded-interfaces) is not an error.

## [Go 1.17](#go-117)

- A slice may be [converted](/Expressions/conversions.html) to an array pointer if the slice and array element types match, and the array is not longer than the slice.
- The built-in [package `unsafe`](/System%20considerations/package_unsafe.html) includes the new functions `Add` and `Slice`.

## [Go 1.18](#go-118)

The 1.18 release adds polymorphic functions and types ("generics") to the language. Specifically:

- The set of [operators and punctuation](/Lexical%20elements/operators_and_punctuation.html) includes the new token `~`.
- Function and type declarations may declare [type parameters](/Declarations%20and%20scope/type_parameter_declarations.html).
- Interface types may [embed arbitrary types](/Types/interface_types.html#general-interfaces) (not just type names of interfaces) as well as union and `~T` type elements.
- The set of [predeclared](/Declarations%20and%20scope/predeclared_identifiers.html) types includes the new types `any` and `comparable`.

## [Go 1.20](#go-120)

- A slice may be [converted](/Expressions/conversions.html) to an array if the slice and array element types match and the array is not longer than the slice.
- The built-in [package `unsafe`](/System%20considerations/package_unsafe.html) includes the new functions `SliceData`, `String`, and `StringData`.
- [Comparable types](/Expressions/comparison_operators.html) (such as ordinary interfaces) may satisfy `comparable` constraints, even if the type arguments are not strictly comparable.

## [Go 1.21](#go-121)

- The set of [predeclared](/Declarations%20and%20scope/predeclared_identifiers.html) functions includes the new functions `min`, `max`, and `clear`.
- [Type inference](/Expressions/type_inference.html) uses the types of interface methods for inference. It also infers type arguments for generic functions assigned to variables or passed as arguments to other (possibly generic) functions.

## [Go 1.22](#go-122)

- In a ["for" statement](/Statements/for_statements.html), each iteration has its own set of iteration variables rather than sharing the same variables in each iteration.
- A "for" statement with ["range" clause](/Statements/for_statements.html#for-statements-with-range-clause) may iterate over integer values from zero to an upper limit.

## [Go 1.23](#go-123)

- A "for" statement with ["range" clause](/Statements/for_statements.html#for-statements-with-range-clause) accepts an iterator function as range expression.

## [Go 1.24](#go-124)

- An [alias declaration](/Declarations%20and%20scope/type_declarations.html#alias-declarations) may declare [type parameters](/Declarations%20and%20scope/type_parameter_declarations.html).

## [Go 1.27](#go-127)

- Function [type inference](/Expressions/type_inference.html) applies in all [assignment contexts](/Properties%20of%20types%20and%20values/assignability.html) involving functions.
- A [method declaration](/Declarations%20and%20scope/method_declarations.html) may declare [type parameters](/Declarations%20and%20scope/type_parameter_declarations.html).
- A key in a struct [composite literal](/Expressions/composite_literals.html) may be any valid field [selector](/Expressions/selectors.html) for the struct type, not just a (top-level) field name of the struct.
