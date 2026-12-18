# [Method sets](#method-sets)

The *method set* of a type determines the methods that can be [called](/Expressions/calls.html) on an [operand](/Expressions/operands.html) of that type. Every type has a (possibly empty) method set associated with it:

- The method set of a [defined type](/Declarations%20and%20scope/type_declarations.html#type-definitions) `T` consists of all [methods](/Declarations%20and%20scope/method_declarations.html) declared with receiver type `T`.
- The method set of a pointer to a defined type `T` (where `T` is neither a pointer nor an interface) is the set of all methods declared with receiver `*T` or `T`.
- The method set of an [interface type](/Types/interface_types.html) is the intersection of the method sets of each type in the interface's [type set](/Types/interface_types.html) (the resulting method set is usually just the set of declared methods in the interface).

Further rules apply to structs (and pointer to structs) containing embedded fields, as described in the section on [struct types](/Types/struct_types.html). Any other type has an empty method set.

In a method set, each method must have a [unique](/Declarations%20and%20scope/uniqueness_of_identifiers.html) non-[blank](/Declarations%20and%20scope/blank_identifier.html) [method name](/Types/interface_types.html#MethodName).
