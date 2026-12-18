# [Clear](#clear)

The built-in function `clear` takes an argument of [map](/Types/map_types.html), [slice](/Types/slice_types.html), or [type parameter](/Declarations%20and%20scope/type_parameter_declarations.html) type, and deletes or zeroes out all elements [[Go 1.21](/Appendix/language_versions.html#go-121)].

<pre class="grammar">
Call        Argument type     Result

clear(m)    map[K]T           deletes all entries, resulting in an
                              empty map (len(m) == 0)

clear(s)    []T               sets all elements up to the length of
                              <code>s</code> to the zero value of T

clear(t)    type parameter    see below
</pre>

If the type of the argument to `clear` is a [type parameter](/Declarations%20and%20scope/type_parameter_declarations.html), all types in its type set must be maps or slices, and `clear` performs the operation corresponding to the actual type argument.

If the map or slice is `nil`, `clear` is a no-op.
