# [문자열 리터럴](#string-literals)

문자열 리터럴은 문자의 시퀀스를 이어 붙여 얻은 [문자열 상수](/Constants/)를 나타낸다. 원시 문자열 리터럴(raw string literals)과 해석 문자열 리터럴(interpreted string literals)의 두 가지 형태가 있다.

원시 문자열 리터럴은 `` `foo` ``처럼 역따옴표(back quotes) 사이에 있는 문자 시퀀스이다. 따옴표 안에는 역따옴표를 제외하면 어떤 문자든 올 수 있다. 원시 문자열 리터럴의 값은 따옴표 사이의 해석되지 않은(암묵적으로 UTF-8로 인코딩된) 문자들로 구성된 문자열이다. 특히 백슬래시는 특별한 의미를 갖지 않으며 문자열에 개행 문자가 포함될 수 있다. 원시 문자열 리터럴 내부의 캐리지 리턴 문자('\r')는 원시 문자열 값에서 버려진다.

해석 문자열 리터럴은 `"bar"`처럼 큰따옴표 사이에 있는 문자 시퀀스이다. 따옴표 안에는 개행 문자와 이스케이프되지 않은 큰따옴표를 제외하면 어떤 문자든 올 수 있다. 따옴표 사이의 텍스트가 리터럴의 값을 형성하며, 백슬래시 이스케이프는 [룬 리터럴](/Lexical%20elements/rune_literals.html)에서와 같은 방식과 같은 제한으로 해석된다(단, `\'`는 허용되지 않고 `\"`는 허용된다). 세 자리 8진수(`\`*nnn*)와 두 자리 16진수(`\x`*nn*) 이스케이프는 결과 문자열의 개별 *바이트*를 나타내며, 그 밖의 모든 이스케이프는 개별 *문자*의 (여러 바이트일 수 있는) UTF-8 인코딩을 나타낸다. 따라서 문자열 리터럴 내부에서 `\377`과 `\xFF`는 값 `0xFF`=255인 단일 바이트를 나타내는 반면, `ÿ`, `\u00FF`, `\U000000FF`, 그리고 `\xc3\xbf`는 문자 U+00FF의 UTF-8 인코딩인 두 바이트 `0xc3` `0xbf`를 나타낸다.

<pre class="ebnf">
<a id="string_lit">string_lit</a>             = <a href="#raw_string_lit">raw_string_lit</a> | <a href="#interpreted_string_lit">interpreted_string_lit</a> .
<a id="raw_string_lit">raw_string_lit</a>         = "`" { <a href="/Source%20code%20representation/characters.html#unicode_char">unicode_char</a> | <a href="/Source%20code%20representation/characters.html#newline">newline</a> } "`" .
<a id="interpreted_string_lit">interpreted_string_lit</a> = `"` { <a href="/Lexical%20elements/rune_literals.html#unicode_value">unicode_value</a> | <a href="/Lexical%20elements/rune_literals.html#byte_value">byte_value</a> } `"` .
</pre>

```go
`abc`                // "abc"와 같음
`\n
\n`                  // "\\n\n\\n"과 같음
"\n"
"\""                 // `"`와 같음
"Hello, world!\n"
"日本語"
"\u65e5本\U00008a9e"
"\xff\u00FF"
"\uD800"             // 허용되지 않음: 서로게이트 반쪽
"\U00110000"         // 허용되지 않음: 유효하지 않은 유니코드 코드 포인트
```

다음 예제들은 모두 같은 문자열을 나타낸다:

```go
"日本語"                                 // UTF-8 입력 텍스트
`日本語`                                 // 원시 리터럴로서의 UTF-8 입력 텍스트
"\u65e5\u672c\u8a9e"                    // 명시적인 유니코드 코드 포인트
"\U000065e5\U0000672c\U00008a9e"        // 명시적인 유니코드 코드 포인트
"\xe6\x97\xa5\xe6\x9c\xac\xe8\xaa\x9e"  // 명시적인 UTF-8 바이트
```

소스 코드에서 악센트와 알파벳 문자를 결합하는 형태처럼 하나의 문자를 두 개의 코드 포인트로 표현한 경우, 이를 룬 리터럴에 넣으면(단일 코드 포인트가 아니므로) 오류가 발생하고, 문자열 리터럴에 넣으면 두 개의 코드 포인트로 나타난다.
