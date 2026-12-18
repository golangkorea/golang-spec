# [Allocation](#allocation)

The built-in function `new` creates a new, initialized [variable](/Variables/) and returns a [pointer](/Types/pointer_types.html) to it. It accepts a single argument, which may be either a type or an expression.

If the argument is a type `T`, then `new(T)` allocates a variable of type `T` initialized to its [zero value](/Program%20initialization%20and%20execution/the_zero_value.html).

If the argument is an expression `x`, then `new(x)` allocates a variable of the type of `x` initialized to the value of `x`. If that value is an untyped constant, it is first implicitly [converted](/Expressions/conversions.html) to its [default type](/Constants/); if it is an untyped boolean value, it is first implicitly converted to type bool. The predeclared identifier `nil` cannot be used as an argument to `new`.

For example, `new(int)` and `new(123)` each return a pointer to a new variable of type `int`. The value of the first variable is `0`, and the value of the second is `123`. Similarly

```go
type S struct { a int; b float64 }
new(S)
```

allocates a variable of type `S`, initializes it (`a=0`, `b=0.0`), and returns a value of type `*S` containing the address of the variable.
