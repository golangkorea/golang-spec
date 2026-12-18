<div align="center">

# Go 프로그래밍 언어 명세 (한국어판)

**공식 [The Go Programming Language Specification](https://go.dev/ref/spec) (Go 1.27)의 한국어 번역 및 영문 대조 정적 웹 뷰어**

[![Deploy GitHub Pages](https://github.com/golangkorea/golang-spec/actions/workflows/deploy.yml/badge.svg)](https://github.com/golangkorea/golang-spec/actions/workflows/deploy.yml)
[![Go Version](https://img.shields.io/badge/Go%20Spec-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev/ref/spec)
[![Dependencies](https://img.shields.io/badge/dependencies-0-34A853)](go.mod)
[![Live Site](https://img.shields.io/badge/GitHub%20Pages-Live-1E1E1E?logo=githubpages&logoColor=white)](https://golangkorea.github.io/golang-spec/)

[🌐 **웹 뷰어 바로가기 (golangkorea.github.io/golang-spec)**](https://golangkorea.github.io/golang-spec/)

</div>

---

## 프로젝트 현황

- **번역 기준 버전**: Go `go1.27` (May 26, 2026) — 공식 [`go.dev/ref/spec`](https://go.dev/ref/spec) 19개 장 · 127개 전체 섹션
- **번역 현황**: 한국어(`ko/`) 100% 완료 · 영문 원문(`en/`) 100% 동기화
- **웹 뷰어**: 외부 의존성 없는 순수 Go 표준 라이브러리 기반 정적 사이트 생성기(`internal/specweb`)로 GitHub Pages에 자동 배포됩니다.
- **주요 반영 내역 (Go 1.9 → Go 1.27)**:
  - **Go 1.13–1.17**: 2진(`0b`)·8진(`0o`) 정수 리터럴, 16진 부동 소수점, 숫자 밑줄 구분자(`_`), 부호 있는 시프트 횟수, 슬라이스→배열 포인터 변환, `unsafe.Add` / `Slice`
  - **Go 1.18–1.20**: 제네릭(타입 매개변수, 일반 인터페이스, `~T` 근사 요소, 합집합 요소, 타입 집합, 인스턴스화, 타입 추론), `any` / `comparable`, 슬라이스→배열 변환, `unsafe.SliceData` / `String` / `StringData`
  - **Go 1.21–1.24**: 내장 함수 `min` / `max` / `clear`, 확장된 타입 추론, `for` 반복별 변수 스코프, 정수 `range`, 이터레이터 함수 `range`, 제네릭 타입 별칭
  - **Go 1.27**: 메서드 선언의 타입 매개변수(제네릭 메서드), 모든 함수 할당 문맥에서의 타입 추론, 구조체 합성 리터럴의 중첩 필드 선택자 키

---

## 오탈자 제보 및 교정 참여 방법

1. [웹 뷰어](https://golangkorea.github.io/golang-spec/) 또는 저장소의 [`ko/`](ko/) 문서를 읽습니다.
2. 오탈자, 어색한 번역, Go 1.27 변경 누락, 용어 개선 의견이 있으면 [GitHub Issues](https://github.com/golangkorea/golang-spec/issues)를 열거나 직접 수정하여 Pull Request를 보내주세요.

---

## 번역 가이드라인

`ko/` 한국어 번역과 교정에 적용하는 기준입니다.

1. **용어 통일 (`ko/GLOSSARY.md`)**: 모든 섹션은 [한국어 용어집](ko/GLOSSARY.md)의 표준 용어를 따릅니다.
   - `alignment` → 정렬 / `blank identifier` → 빈 식별자 / `character` → 문자 / `exported` → 내보낸
   - `illegal` → 허용되지 않는다 / `type alias` → 타입 별칭 / `type identity` → 타입 동일성
   - `assignability` → 할당 가능성 / `underlying type` → 기저 타입 / `untyped` → 타입 없는 / `representability` → 표현 가능성
   - `type parameter` → 타입 매개변수 / `type argument` → 타입 인자 / `type constraint` → 타입 제약 / `type set` → 타입 집합 / `type inference` → 타입 추론 / `instantiation` → 인스턴스화
2. **타입 표기**: Go 코드 키워드와 맞물리는 타입 이름은 아래와 같이 표기합니다.
   > 불리언 타입, 숫자 타입, string 타입, 배열 타입, 슬라이스 타입, struct 타입, 포인터 타입, 함수 타입, interface 타입, map 타입, 채널 타입
3. **EBNF 문법 블록 유지**: `<pre class="ebnf">` 및 `<pre class="grammar">` 내 생산 규칙, 토큰, HTML `<a id="...">` / `<a href="...">` 앵커는 원문 그대로 유지합니다 (`/* ... */` 주석만 번역 가능).
4. **제목 및 앵커 일치**: `# [한글 제목](#exact-en-anchor)`와 `## [한글 소제목](#exact-en-anchor)`의 앵커 ID는 대응하는 `en/` 문서 및 공식 스펙의 앵커 규칙과 동일하게 유지합니다.
5. **문체**: 서술문 종결어미는 해라체(`~하다`, `~이다`, `~한다`)로 통일합니다.

---

## 로컬 실행 및 검증

### 사전 요구사항

- **Go 1.26 이상** (웹 뷰어 빌드 및 테스트)
- **Python 3.10 이상** (공식 영문 스펙 동기화 및 링크/구조 무결성 검증)

```sh
# 1. 저장소 클론
git clone https://github.com/golangkorea/golang-spec.git
cd golang-spec

# 2. 명세 파일·내부 링크·앵커·EBNF 무결성 검증
python3 scripts/verify_spec.py

# 3. Go 정적 분석 및 테스트 (생성된 모든 HTML 내부 링크 전수 검사 포함)
go vet ./...
go test -race -v ./...

# 4. 로컬 미리보기 서버 실행 (http://localhost:8080)
go run . -serve :8080

# 5. 정적 사이트 번들 생성 (dist/ 출력)
go run . -out dist
```

공식 영문 원문(`en/`)을 `https://go.dev/ref/spec`에서 다시 동기화하려면:

```sh
python3 scripts/sync_en_spec.py
```

---

## 커뮤니티 채널

GDG Golang Korea 커뮤니티에서 함께 Go 이야기를 나눌 수 있습니다.

- **Discord**: https://discord.gg/v75QvczKCh
- **Slack**: https://app.slack.com/t/golang-korea/join/Hc9Cghwdb6p
- **GitHub**: https://github.com/golangkorea
