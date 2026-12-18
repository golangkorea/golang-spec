# golang-spec (한국어판)

이 문서는 공식 [Go 프로그래밍 언어 명세 (The Go Programming Language Specification)](https://go.dev/ref/spec) **Go 1.27** 버전을 한국어로 번역한 프로젝트의 안내 문서입니다.

- **웹 뷰어**: [golangkorea.github.io/golang-spec](https://golangkorea.github.io/golang-spec/)
- **저장소**: [github.com/golangkorea/golang-spec](https://github.com/golangkorea/golang-spec)
- **이슈 및 토론**: [GitHub Issues](https://github.com/golangkorea/golang-spec/issues)

---

## 기여 절차

1. [golangkorea/golang-spec](https://github.com/golangkorea/golang-spec) 저장소를 Fork하고 새 브랜치를 만듭니다.
2. [`ko/`](https://github.com/golangkorea/golang-spec/tree/master/ko) 디렉터리의 Markdown 문서나 [`GLOSSARY.md`](GLOSSARY.md)를 수정합니다.
3. 로컬에서 아래 검증 명령이 모두 통과하는지 확인합니다.

```sh
python3 scripts/verify_spec.py
go test -race -v ./...
```

4. 변경 내용을 정리하여 Pull Request를 생성합니다. `master` 브랜치에 병합되면 GitHub Actions를 통해 GitHub Pages에 자동 배포됩니다.

---

## 번역 및 편집 규칙

1. **용어 일관성**: 모든 문서의 전문 용어는 [`GLOSSARY.md`](GLOSSARY.md)를 기준으로 번역합니다.
2. **목차 및 제목 동기화**: 각 문서의 `# [한글 제목](#anchor)`는 [`SUMMARY.md`](https://github.com/golangkorea/golang-spec/blob/master/ko/SUMMARY.md)의 항목 이름과 일치시키고, `#anchor`는 대응하는 `en/` 문서의 앵커 ID와 동일하게 유지합니다.
3. **EBNF 및 문법 블록**: `<pre class="ebnf">`와 `<pre class="grammar">` 블록의 생산 규칙, `<a id="...">`, `<a href="...">` 경로는 수정하지 않고 원문 그대로 유지합니다.
4. **내부 링크**: 다른 섹션을 참조할 때는 대응하는 `en/` 문서와 동일한 경로(`/Types/interface_types.html#basic-interfaces` 등)를 사용하고 링크 텍스트만 한국어로 번역합니다.
5. **타입 표기**: `불리언 타입`, `숫자 타입`, `string 타입`, `배열 타입`, `슬라이스 타입`, `struct 타입`, `포인터 타입`, `함수 타입`, `interface 타입`, `map 타입`, `채널 타입`으로 통일합니다.
6. **문체**: 서술문은 해라체(`~하다`, `~이다`, `~한다`)로 작성합니다.
7. **Go 버전 태그**: `[[Go 1.18](/Appendix/language_versions.html#go-118)]` 같은 버전 표기는 삭제하지 않고 그대로 유지합니다.
