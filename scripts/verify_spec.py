#!/usr/bin/env python3
"""Verify file parity, internal links, anchors, EBNF IDs, and Korean translation completeness."""

from __future__ import annotations

import argparse
import re
import sys
import urllib.parse
from pathlib import Path

HANGUL_RE = re.compile(r"[\uac00-\ud7a3]")
ALPHA_RE = re.compile(r"[A-Za-z]")
SUMMARY_LINK_RE = re.compile(r"\[[^\]]+\]\(([^)]+)\)")
MD_LINK_RE = re.compile(r"(?<!!)\[[^\]]+\]\(([^)\s]+)\)")
HTML_HREF_RE = re.compile(r'<a[^>]*\bhref="([^"]+)"')
HTML_ID_RE = re.compile(r'\bid="([^"]+)"')
HEADING_RE = re.compile(r"^(#{1,3})\s+\[.*?\]\(#([^)]+)\)\s*$")


def parse_summary(summary_path: Path) -> list[str]:
    text = summary_path.read_text(encoding="utf-8")
    paths = [m.group(1) for m in SUMMARY_LINK_RE.finditer(text)]
    return paths


def collect_file_anchors(md_text: str) -> set[str]:
    anchors: set[str] = set()
    in_fence = False
    for line in md_text.splitlines():
        s = line.strip()
        if s.startswith("```"):
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        hm = HEADING_RE.match(s)
        if hm:
            anchors.add(hm.group(2))
        for aid in HTML_ID_RE.findall(line):
            anchors.add(aid)
    return anchors


def resolve_target(url: str, current_rel: str, valid_files: set[str]) -> tuple[str | None, str | None, str | None]:
    """Return (target_rel_md, anchor, error_msg)."""
    if url.startswith(("http://", "https://", "mailto:")):
        return None, None, None
    if url.startswith("#"):
        return current_rel, url[1:], None
    if not url.startswith("/"):
        # Relative link inside markdown (e.g. from README)
        base_dir = Path(current_rel).parent
        rel_part, _, frag = url.partition("#")
        cand = (base_dir / urllib.parse.unquote(rel_part)).as_posix()
        if cand in valid_files:
            return cand, frag or None, None
        return None, None, f"Relative link does not resolve: {url}"

    path_part, _, frag = url.partition("#")
    decoded = urllib.parse.unquote(path_part.lstrip("/"))
    if decoded == "":
        target = "README.md"
    elif decoded.endswith("/"):
        target = decoded + "README.md"
    elif decoded.endswith(".html"):
        target = decoded[:-5] + ".md"
    elif decoded.endswith(".md"):
        target = decoded
    else:
        target = decoded + "/README.md"

    if target not in valid_files:
        return None, None, f"Missing target file for link {url} -> {target}"
    return target, frag or None, None


def extract_structure(md_text: str) -> tuple[list[tuple[int, str]], list[str], int, int]:
    """Return (headings[(level, anchor)], ebnf_ids, fence_count, raw_pre_count)."""
    headings: list[tuple[int, str]] = []
    ebnf_ids: list[str] = []
    fence_count = 0
    raw_pre_count = 0

    in_fence = False
    in_pre = False
    in_ebnf = False
    for line in md_text.splitlines():
        s = line.strip()
        if s.startswith("```"):
            if not in_fence:
                fence_count += 1
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        if s.startswith("<pre"):
            in_pre = True
            raw_pre_count += 1
            in_ebnf = 'class="ebnf"' in s
        if in_pre:
            if in_ebnf:
                ebnf_ids.extend(HTML_ID_RE.findall(line))
            if "</pre>" in s:
                in_pre = False
                in_ebnf = False
            continue
        hm = HEADING_RE.match(s)
        if hm:
            headings.append((len(hm.group(1)), hm.group(2)))
    return headings, ebnf_ids, fence_count, raw_pre_count


def find_untranslated_lines(md_text: str) -> list[tuple[int, str]]:
    """Find prose lines in ko/ that look like untranslated English (>40 ASCII letters, 0 Hangul)."""
    issues: list[tuple[int, str]] = []
    in_fence = False
    in_pre = False
    for lineno, line in enumerate(md_text.splitlines(), 1):
        s = line.strip()
        if s.startswith("```"):
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        if s.startswith("<pre"):
            in_pre = True
        if in_pre:
            if "</pre>" in s:
                in_pre = False
            continue
        if not s:
            continue
        # Strip inline code and markdown links' URLs before checking English prose
        cleaned = re.sub(r"``[^`]+``|`[^`]+`", "", s)
        cleaned = re.sub(r"\[([^\]]*)\]\([^)]+\)", r"\1", cleaned)
        cleaned = re.sub(r"<[^>]+>", "", cleaned)
        if HANGUL_RE.search(cleaned):
            continue
        alpha_count = len(ALPHA_RE.findall(cleaned))
        if alpha_count > 40:
            issues.append((lineno, s[:100]))
    return issues


def check_lang(lang_dir: Path, check_korean_prose: bool = False) -> tuple[list[str], set[str], dict[str, str]]:
    errors: list[str] = []
    summary_path = lang_dir / "SUMMARY.md"
    if not summary_path.exists():
        return [f"Missing {summary_path}"], set(), {}

    summary_entries = parse_summary(summary_path)
    expected_sections = [p for p in summary_entries if p != "README.md"]
    if len(expected_sections) != 127:
        errors.append(f"{summary_path}: expected 127 sections, found {len(expected_sections)}")

    actual_files = {
        p.relative_to(lang_dir).as_posix()
        for p in lang_dir.rglob("*.md")
    }
    expected_set = set(summary_entries) | {"README.md", "SUMMARY.md", "GLOSSARY.md"}

    missing = sorted(expected_set - actual_files)
    extra = sorted(actual_files - expected_set)
    if missing:
        errors.append(f"{lang_dir.name}: missing files: {missing}")
    if extra:
        errors.append(f"{lang_dir.name}: unexpected extra files: {extra}")

    texts: dict[str, str] = {}
    anchors_by_file: dict[str, set[str]] = {}
    for rel in sorted(actual_files & expected_set):
        txt = (lang_dir / rel).read_text(encoding="utf-8")
        texts[rel] = txt
        anchors_by_file[rel] = collect_file_anchors(txt)

    # Check links in all section files
    for rel in expected_sections:
        if rel not in texts:
            continue
        txt = texts[rel]
        in_fence = False
        for lineno, line in enumerate(txt.splitlines(), 1):
            s = line.strip()
            if s.startswith("```"):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            # Check HTML hrefs first
            for url in HTML_HREF_RE.findall(line):
                target, frag, err = resolve_target(url, rel, expected_set)
                if err:
                    errors.append(f"{lang_dir.name}/{rel}:{lineno}: {err}")
                elif target and frag and frag not in anchors_by_file.get(target, set()):
                    errors.append(f"{lang_dir.name}/{rel}:{lineno}: broken anchor #{frag} in {target} (from {url})")
            # Check Markdown links outside HTML tags
            line_no_code = re.sub(r"``[^`]+``|`[^`]+`", "", line)
            for url in MD_LINK_RE.findall(line_no_code):
                target, frag, err = resolve_target(url, rel, expected_set)
                if err:
                    errors.append(f"{lang_dir.name}/{rel}:{lineno}: {err}")
                elif target and frag and frag not in anchors_by_file.get(target, set()):
                    errors.append(f"{lang_dir.name}/{rel}:{lineno}: broken anchor #{frag} in {target} (from {url})")

        if check_korean_prose:
            untrans = find_untranslated_lines(txt)
            for lineno, snippet in untrans:
                errors.append(f"{lang_dir.name}/{rel}:{lineno}: possibly untranslated prose: {snippet}")

    return errors, set(expected_sections), texts


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo-root", default=".", help="Path to golang-spec repository root")
    parser.add_argument("--en-only", action="store_true", help="Only verify en/ directory")
    parser.add_argument("--files", nargs="*", help="Optional subset of ko/ relative paths to check against en/")
    args = parser.parse_args()

    repo_root = Path(args.repo_root).resolve()
    en_errors, en_sections, en_texts = check_lang(repo_root / "en", check_korean_prose=False)
    all_errors = list(en_errors)

    if not args.en_only:
        ko_errors, ko_sections, ko_texts = check_lang(repo_root / "ko", check_korean_prose=True)
        if args.files:
            # Filter ko_errors to only requested files
            prefixes = tuple(f"ko/{f}:" for f in args.files)
            ko_errors = [e for e in ko_errors if e.startswith(prefixes)]
            check_list = args.files
        else:
            all_errors.extend(ko_errors)
            check_list = sorted(en_sections & ko_sections)
            if en_sections != ko_sections:
                all_errors.append(f"Section set mismatch: en-ko={sorted(en_sections - ko_sections)}, ko-en={sorted(ko_sections - en_sections)}")

        if args.files:
            all_errors.extend(ko_errors)

        for rel in check_list:
            if rel not in en_texts or rel not in ko_texts:
                all_errors.append(f"Missing pair for {rel}")
                continue
            en_h, en_ebnf, en_fence, en_pre = extract_structure(en_texts[rel])
            ko_h, ko_ebnf, ko_fence, ko_pre = extract_structure(ko_texts[rel])
            if en_h != ko_h:
                all_errors.append(f"ko/{rel}: heading/anchor mismatch: en={en_h} vs ko={ko_h}")
            if en_ebnf != ko_ebnf:
                all_errors.append(f"ko/{rel}: EBNF id mismatch: en={en_ebnf} vs ko={ko_ebnf}")
            if en_fence != ko_fence or en_pre != ko_pre:
                all_errors.append(f"ko/{rel}: code/pre block count mismatch: en=({en_fence},{en_pre}) vs ko=({ko_fence},{ko_pre})")

    if all_errors:
        for e in all_errors:
            print(f"ERROR: {e}", file=sys.stderr)
        print(f"\nVerification FAILED with {len(all_errors)} error(s).", file=sys.stderr)
        return 1

    print("Verification PASSED: 0 errors.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
