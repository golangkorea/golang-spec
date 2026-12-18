# [Close](#close)

For a channel `ch`, the built-in function `close(ch)` records that no more values will be sent on the channel. It is an error if `ch` is a receive-only channel. Sending to or closing a closed channel causes a [run-time panic](/Run-time%20panics/). Closing the nil channel also causes a [run-time panic](/Run-time%20panics/). After calling `close`, and after any previously sent values have been received, receive operations will return the zero value for the channel's type without blocking. The multi-valued [receive operation](/Expressions/receive_operator.html) returns a received value along with an indication of whether the channel is closed.

If the type of the argument to `close` is a [type parameter](/Declarations%20and%20scope/type_parameter_declarations.html), all types in its type set must be channels. It is an error if any of those channels is a receive-only channel.
