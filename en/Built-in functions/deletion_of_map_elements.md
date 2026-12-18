# [Deletion of map elements](#deletion-of-map-elements)

The built-in function `delete` removes the element with key `k` from a [map](/Types/map_types.html) `m`. The value `k` must be [assignable](/Properties%20of%20types%20and%20values/assignability.html) to the key type of `m`.

<pre class="grammar">
delete(m, k)  // remove element m[k] from map m
</pre>

If the type of `m` is a [type parameter](/Declarations%20and%20scope/type_parameter_declarations.html), all types in that type set must be maps, and they must all have identical key types.

If the map `m` is `nil` or the element `m[k]` does not exist, `delete` is a no-op.
