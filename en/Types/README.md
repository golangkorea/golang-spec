# [Types](#types)

A type determines a set of values together with operations and methods specific to those values. A type may be denoted by a *type name*, if it has one, which must be followed by [type arguments](/Expressions/instantiations.html) if the type is generic. A type may also be specified using a *type literal*, which composes a type from existing types.

<pre class="ebnf">
<a id="Type">Type</a>     = <a href="#TypeName">TypeName</a> [ <a href="#TypeArgs">TypeArgs</a> ] | <a href="#TypeLit">TypeLit</a> | "(" <a href="#Type">Type</a> ")" .
<a id="TypeName">TypeName</a> = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> | <a href="/Expressions/qualified_identifiers.html#QualifiedIdent">QualifiedIdent</a> .
<a id="TypeArgs">TypeArgs</a> = "[" <a href="#TypeList">TypeList</a> [ "," ] "]" .
<a id="TypeList">TypeList</a> = <a href="#Type">Type</a> { "," <a href="#Type">Type</a> } .
<a id="TypeLit">TypeLit</a>  = <a href="/Types/array_types.html#ArrayType">ArrayType</a> | <a href="/Types/struct_types.html#StructType">StructType</a> | <a href="/Types/pointer_types.html#PointerType">PointerType</a> | <a href="/Types/function_types.html#FunctionType">FunctionType</a> | <a href="/Types/interface_types.html#InterfaceType">InterfaceType</a> |
           <a href="/Types/slice_types.html#SliceType">SliceType</a> | <a href="/Types/map_types.html#MapType">MapType</a> | <a href="/Types/channel_types.html#ChannelType">ChannelType</a> .
</pre>

The language [predeclares](/Declarations%20and%20scope/predeclared_identifiers.html) certain type names. Others are introduced with [type declarations](/Declarations%20and%20scope/type_declarations.html) or [type parameter lists](/Declarations%20and%20scope/type_parameter_declarations.html). *Composite types*—array, struct, pointer, function, interface, slice, map, and channel types—may be constructed using type literals.

[Predeclared](/Declarations%20and%20scope/predeclared_identifiers.html) types (excluding `any`), [defined types](/Declarations%20and%20scope/type_declarations.html#type-definitions), and [type parameters](/Declarations%20and%20scope/type_parameter_declarations.html) are called *named types*. An [alias](/Declarations%20and%20scope/type_declarations.html#alias-declarations) denotes a named type if the type given in the alias declaration is a named type. All named types are [distinct](/Properties%20of%20types%20and%20values/type_identity.html).
