# [Predeclared identifiers](#predeclared-identifiers)

The following identifiers are implicitly declared in the [universe block](/Blocks/) [[Go 1.18](/Appendix/language_versions.html#go-118)] [[Go 1.21](/Appendix/language_versions.html#go-121)]:

<pre class="grammar">
Types:
	any bool byte comparable
	complex64 complex128 error float32 float64
	int int8 int16 int32 int64 rune string
	uint uint8 uint16 uint32 uint64 uintptr

Constants:
	true false iota

Zero value:
	nil

Functions:
	append cap clear close complex copy delete imag len
	make max min new panic print println real recover
</pre>
