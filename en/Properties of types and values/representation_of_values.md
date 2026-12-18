# [Representation of values](#representation-of-values)

Values of predeclared types (see below for the interfaces `any` and `error`), arrays, and structs are self-contained: Each such value contains a complete copy of all its data, and [variables](/Variables/) of such types store the entire value. For instance, an array variable provides the storage (the variables) for all elements of the array. The respective [zero values](/Program%20initialization%20and%20execution/the_zero_value.html) are specific to the value's types; they are never `nil`.

Non-nil pointer, function, slice, map, and channel values contain references to underlying data which may be shared by multiple values:

- A pointer value is a reference to the variable holding the pointer base type value.
- A function value contains references to the (possibly [anonymous](/Expressions/function_literals.html)) function and enclosed variables.
- A slice value contains the slice length, capacity, and a reference to its [underlying array](/Types/slice_types.html).
- A map or channel value is a reference to the implementation-specific data structure of the map or channel.

An interface value may be self-contained or contain references to underlying data depending on the interface's [dynamic type](/Variables/). The predeclared identifier `nil` is the zero value for types whose values can contain references.

When multiple values share underlying data, changing one value may change another. For instance, changing an element of a [slice](/Types/slice_types.html) will change that element in the underlying array for all slices that share the array.
