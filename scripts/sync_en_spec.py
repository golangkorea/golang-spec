#!/usr/bin/env python3
"""Sync the English Go Language Specification (en/) from https://go.dev/ref/spec."""

from __future__ import annotations

import argparse
import html as html_lib
import os
import re
import shutil
import urllib.parse
import urllib.request
from dataclasses import dataclass, field
from html.parser import HTMLParser
from pathlib import Path

SPEC_URL = "https://go.dev/ref/spec"
VOID_TAGS = {"br", "hr", "img", "input", "meta", "link", "wbr"}


@dataclass
class Node:
    tag: str  # "#text" for text nodes
    attrs: dict[str, str] = field(default_factory=dict)
    children: list["Node"] = field(default_factory=list)
    text: str = ""

    def attr(self, name: str, default: str = "") -> str:
        return self.attrs.get(name, default)


class TreeBuilder(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=False)
        self.root = Node("root")
        self.stack: list[Node] = [self.root]

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        tag = tag.lower()
        attr_dict = {k.lower(): (v if v is not None else "") for k, v in attrs}
        node = Node(tag=tag, attrs=attr_dict)
        self.stack[-1].children.append(node)
        if tag not in VOID_TAGS:
            self.stack.append(node)

    def handle_startendtag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        tag = tag.lower()
        attr_dict = {k.lower(): (v if v is not None else "") for k, v in attrs}
        node = Node(tag=tag, attrs=attr_dict)
        self.stack[-1].children.append(node)

    def handle_endtag(self, tag: str) -> None:
        tag = tag.lower()
        if tag in VOID_TAGS:
            return
        for idx in range(len(self.stack) - 1, 0, -1):
            if self.stack[idx].tag == tag:
                del self.stack[idx:]
                return

    def handle_data(self, data: str) -> None:
        self.stack[-1].children.append(Node(tag="#text", text=data))

    def handle_entityref(self, name: str) -> None:
        self.stack[-1].children.append(Node(tag="#text", text=f"&{name};"))

    def handle_charref(self, name: str) -> None:
        self.stack[-1].children.append(Node(tag="#text", text=f"&#{name};"))


def find_first(node: Node, tag: str) -> Node | None:
    if node.tag == tag:
        return node
    for child in node.children:
        found = find_first(child, tag)
        if found is not None:
            return found
    return None


def plain_text(node: Node) -> str:
    if node.tag == "#text":
        return html_lib.unescape(node.text)
    if node.tag == "br":
        return " "
    return "".join(plain_text(c) for c in node.children)


def raw_text(node: Node) -> str:
    if node.tag == "#text":
        return node.text
    parts = [raw_text(c) for c in node.children]
    if node.tag in VOID_TAGS:
        return f"<{node.tag}>"
    attrs = "".join(f' {k}="{html_lib.escape(v, quote=True)}"' for k, v in node.attrs.items())
    return f"<{node.tag}{attrs}>{''.join(parts)}</{node.tag}>"


def file_slug(title: str) -> str:
    return re.sub(r"[^a-zA-Z0-9,\-_ ]", "", title).lower().replace(" ", "_")


def anchor_slug(title: str) -> str:
    s = title.lower()
    s = re.sub(r"[^a-z0-9\- ]", "", s)
    s = re.sub(r"\s+", "-", s.strip())
    s = re.sub(r"-{2,}", "-", s)
    return s


def url_path_for(rel_md: str) -> str:
    """Convert relative .md path (e.g. 'Types/interface_types.md') to internal site URL."""
    parts = rel_md.split("/")
    if parts[-1] == "README.md":
        encoded = "/".join(urllib.parse.quote(p, safe="") for p in parts[:-1])
        return f"/{encoded}/" if encoded else "/"
    dir_parts = [urllib.parse.quote(p, safe="") for p in parts[:-1]]
    file_part = urllib.parse.quote(parts[-1][:-3], safe=",") + ".html"
    return "/" + "/".join(dir_parts + [file_part])


@dataclass
class Section:
    level: int  # 2 or 3
    title: str
    html_id: str
    rel_md: str
    chapter: str
    nodes: list[Node] = field(default_factory=list)


def extract_sections(article: Node) -> tuple[str, list[Section]]:
    version_text = ""
    sections: list[Section] = []
    cur_chapter = ""
    cur_section: Section | None = None

    for child in article.children:
        if child.tag == "#text":
            continue
        if child.tag == "div" and child.attr("id") == "nav":
            continue
        if child.tag == "h1":
            continue
        if child.tag == "h2" and "subtitle" in child.attr("class").split():
            version_text = " ".join(plain_text(child).split())
            continue
        if child.tag == "h2":
            title = " ".join(plain_text(child).split())
            html_id = child.attr("id")
            cur_chapter = title
            cur_section = Section(
                level=2,
                title=title,
                html_id=html_id,
                rel_md=f"{title}/README.md",
                chapter=cur_chapter,
            )
            sections.append(cur_section)
            continue
        if child.tag == "h3":
            title = " ".join(plain_text(child).split())
            html_id = child.attr("id")
            slug = file_slug(title)
            cur_section = Section(
                level=3,
                title=title,
                html_id=html_id,
                rel_md=f"{cur_chapter}/{slug}.md",
                chapter=cur_chapter,
            )
            sections.append(cur_section)
            continue
        if cur_section is not None:
            cur_section.nodes.append(child)

    return version_text, sections


def collect_anchors(sections: list[Section]) -> dict[str, tuple[str, str]]:
    """Map every HTML id -> (rel_md, target_anchor)."""
    anchors: dict[str, tuple[str, str]] = {}

    def walk(node: Node, rel_md: str) -> None:
        if node.tag == "h4":
            title = " ".join(plain_text(node).split())
            slug = anchor_slug(title)
            hid = node.attr("id")
            if hid:
                anchors[hid] = (rel_md, slug)
            anchors[slug] = (rel_md, slug)
        elif node.tag == "a":
            aid = node.attr("id")
            if aid:
                anchors[aid] = (rel_md, aid)
        elif node.attr("id"):
            anchors[node.attr("id")] = (rel_md, node.attr("id"))
        for c in node.children:
            walk(c, rel_md)

    for sec in sections:
        if sec.html_id:
            anchors[sec.html_id] = (sec.rel_md, "")
        for n in sec.nodes:
            walk(n, sec.rel_md)

    return anchors


def resolve_href(href: str, current_md: str, anchors: dict[str, tuple[str, str]]) -> str:
    if not href:
        return href
    if href.startswith("http://") or href.startswith("https://"):
        return href
    if href.startswith("#"):
        key = href[1:]
        if key not in anchors:
            raise ValueError(f"Unresolved internal anchor #{key} in {current_md}")
        target_md, target_anchor = anchors[key]
        if target_md == current_md:
            return f"#{target_anchor}" if target_anchor else "#" + anchor_slug(current_md.rsplit("/", 1)[-1][:-3])
        base = url_path_for(target_md)
        return f"{base}#{target_anchor}" if target_anchor else base
    if href.startswith("/"):
        return f"https://go.dev{href}"
    return href


def format_inline_code(text: str) -> str:
    if "`" in text:
        if text.startswith("`") or text.endswith("`"):
            return f"`` {text} ``"
        return f"``{text}``"
    return f"`{text}`"


def render_inline(node: Node, current_md: str, anchors: dict[str, tuple[str, str]], collapse_ws: bool = True) -> str:
    if node.tag == "#text":
        t = html_lib.unescape(node.text)
        if collapse_ws:
            t = re.sub(r"[ \t\r\n]+", " ", t)
        return t
    if node.tag == "br":
        return "<br>\n"
    if node.tag == "code":
        inner = plain_text(node)
        return format_inline_code(inner)
    if node.tag in ("i", "em"):
        inner = "".join(render_inline(c, current_md, anchors, collapse_ws) for c in node.children).strip()
        if not inner:
            return ""
        return f"*{inner}*"
    if node.tag in ("b", "strong"):
        inner = "".join(render_inline(c, current_md, anchors, collapse_ws) for c in node.children).strip()
        if not inner:
            return ""
        return f"**{inner}**"
    if node.tag == "sub":
        inner = "".join(render_inline(c, current_md, anchors, collapse_ws) for c in node.children)
        return f"<sub>{inner}</sub>"
    if node.tag == "sup":
        inner = "".join(render_inline(c, current_md, anchors, collapse_ws) for c in node.children)
        return f"<sup>{inner}</sup>"
    if node.tag == "a":
        href = node.attr("href")
        # If link wraps only <code>...</code>, place backticks inside link text cleanly.
        inner = "".join(render_inline(c, current_md, anchors, collapse_ws) for c in node.children).strip()
        if not href:
            return inner
        resolved = resolve_href(href, current_md, anchors)
        return f"[{inner}]({resolved})"
    return "".join(render_inline(c, current_md, anchors, collapse_ws) for c in node.children)


def render_raw_pre(node: Node, current_md: str, anchors: dict[str, tuple[str, str]]) -> str:
    """Render <pre class='ebnf'|'grammar'> or <pre> with sub/html as clean raw HTML."""
    cls = node.attr("class").strip()
    open_tag = f'<pre class="{cls}">' if cls else "<pre>"

    def render_pre_child(n: Node) -> str:
        if n.tag == "#text":
            return n.text
        if n.tag == "a":
            attrs_parts: list[str] = []
            if n.attr("id"):
                attrs_parts.append(f'id="{html_lib.escape(n.attr("id"), quote=True)}"')
            if n.attr("href"):
                resolved = resolve_href(n.attr("href"), current_md, anchors)
                attrs_parts.append(f'href="{html_lib.escape(resolved, quote=True)}"')
            inner = "".join(render_pre_child(c) for c in n.children)
            attr_str = (" " + " ".join(attrs_parts)) if attrs_parts else ""
            return f"<a{attr_str}>{inner}</a>"
        if n.tag in ("code", "sub", "sup", "i", "b"):
            inner = "".join(render_pre_child(c) for c in n.children)
            return f"<{n.tag}>{inner}</{n.tag}>"
        return raw_text(n)

    inner = "".join(render_pre_child(c) for c in node.children)
    # Trim single leading/trailing newline inside <pre> for neatness while keeping internal layout.
    if inner.startswith("\n"):
        inner = inner[1:]
    if inner.endswith("\n"):
        inner = inner[:-1]
    return f"{open_tag}\n{inner}\n</pre>"


def has_html_children(node: Node) -> bool:
    for c in node.children:
        if c.tag != "#text":
            return True
    return False


def detect_fence_lang(code_text: str) -> str:
    stripped = code_text.lstrip()
    if stripped.startswith(("Range expression", "Precedence    Operator", "Call ", "Method name")):
        return ""
    return "go"


def render_pre(node: Node, current_md: str, anchors: dict[str, tuple[str, str]]) -> str:
    cls = node.attr("class").strip()
    if cls in ("ebnf", "grammar") or has_html_children(node):
        return render_raw_pre(node, current_md, anchors)
    text = html_lib.unescape("".join(c.text for c in node.children))
    text = text.strip("\n")
    # Preserve blank lines only inside; remove trailing whitespace per line? Keep code intact.
    lang = detect_fence_lang(text)
    fence = f"```{lang}" if lang else "```"
    return f"{fence}\n{text}\n```"


def render_list(node: Node, current_md: str, anchors: dict[str, tuple[str, str]], indent: int = 0) -> str:
    ordered = node.tag == "ol"
    items_out: list[str] = []
    prefix_space = " " * indent
    idx = 0

    for child in node.children:
        if child.tag != "li":
            continue
        idx += 1
        marker = f"{idx}." if ordered else "-"
        cont_indent = indent + len(marker) + 1

        # Partition <li> children into inline segments and block elements (<p>, <pre>, <ul>, <ol>)
        blocks: list[tuple[str, object]] = []
        inline_buf: list[Node] = []

        def flush_inline() -> None:
            if inline_buf:
                txt = "".join(render_inline(n, current_md, anchors) for n in inline_buf).strip()
                if txt:
                    blocks.append(("text", txt))
                inline_buf.clear()

        for li_child in child.children:
            if li_child.tag in ("p", "pre", "ul", "ol"):
                flush_inline()
                blocks.append((li_child.tag, li_child))
            else:
                inline_buf.append(li_child)
        flush_inline()

        if not blocks:
            items_out.append(f"{prefix_space}{marker}")
            continue

        li_lines: list[str] = []
        first_done = False
        for btype, bval in blocks:
            if btype == "text":
                txt = str(bval)
                if not first_done:
                    li_lines.append(f"{prefix_space}{marker} {txt}")
                    first_done = True
                else:
                    li_lines.append("")
                    li_lines.append(f"{' ' * cont_indent}{txt}")
            elif btype == "p":
                pnode: Node = bval  # type: ignore[assignment]
                txt = "".join(render_inline(n, current_md, anchors) for n in pnode.children).strip()
                if txt:
                    if not first_done:
                        li_lines.append(f"{prefix_space}{marker} {txt}")
                        first_done = True
                    else:
                        li_lines.append("")
                        li_lines.append(f"{' ' * cont_indent}{txt}")
            elif btype == "pre":
                prenode: Node = bval  # type: ignore[assignment]
                rendered = render_pre(prenode, current_md, anchors)
                indented = "\n".join(
                    ((" " * cont_indent + ln) if ln != "" else "")
                    for ln in rendered.splitlines()
                )
                if not first_done:
                    li_lines.append(f"{prefix_space}{marker}\n{indented}")
                    first_done = True
                else:
                    li_lines.append("")
                    li_lines.append(indented)
            elif btype in ("ul", "ol"):
                sublist: Node = bval  # type: ignore[assignment]
                rendered = render_list(sublist, current_md, anchors, indent=cont_indent)
                if not first_done:
                    li_lines.append(f"{prefix_space}{marker}\n{rendered}")
                    first_done = True
                else:
                    li_lines.append("")
                    li_lines.append(rendered)

        items_out.append("\n".join(li_lines))

    return "\n".join(items_out)


def render_section(sec: Section, anchors: dict[str, tuple[str, str]]) -> str:
    slug = anchor_slug(sec.title)
    parts: list[str] = [f"# [{sec.title}](#{slug})"]

    for node in sec.nodes:
        if node.tag == "#text":
            txt = html_lib.unescape(node.text).strip()
            if txt:
                parts.append(txt)
            continue
        if node.tag == "p":
            txt = "".join(render_inline(c, sec.rel_md, anchors) for c in node.children).strip()
            if txt:
                parts.append(txt)
            continue
        if node.tag == "h4":
            h4_title = " ".join(plain_text(node).split())
            h4_slug = anchor_slug(h4_title)
            parts.append(f"## [{h4_title}](#{h4_slug})")
            continue
        if node.tag == "pre":
            parts.append(render_pre(node, sec.rel_md, anchors))
            continue
        if node.tag in ("ul", "ol"):
            rendered = render_list(node, sec.rel_md, anchors)
            if rendered:
                parts.append(rendered)
            continue
        # Fallback for any unexpected inline/block element
        txt = "".join(render_inline(c, sec.rel_md, anchors) for c in node.children).strip()
        if txt:
            parts.append(txt)

    return "\n\n".join(parts).rstrip() + "\n"


def render_summary(sections: list[Section]) -> str:
    lines = ["# Summary", "", "* [README](README.md)"]
    for sec in sections:
        if sec.level == 2:
            lines.append(f"* [{sec.title}]({sec.rel_md})")
        else:
            lines.append(f"   * [{sec.title}]({sec.rel_md})")
    return "\n".join(lines) + "\n"


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo-root", default=".", help="Path to golang-spec repository root")
    parser.add_argument("--input", default="", help="Optional local HTML file instead of fetching go.dev/ref/spec")
    parser.add_argument("--save-html", default="", help="Optional path to save fetched HTML")
    args = parser.parse_args()

    repo_root = Path(args.repo_root).resolve()
    en_dir = repo_root / "en"

    if args.input:
        raw_html = Path(args.input).read_text(encoding="utf-8")
    else:
        req = urllib.request.Request(SPEC_URL, headers={"User-Agent": "golangkorea-golang-spec-sync/1.0"})
        with urllib.request.urlopen(req, timeout=30) as resp:
            raw_html = resp.read().decode("utf-8")

    if args.save_html:
        Path(args.save_html).write_text(raw_html, encoding="utf-8")

    tb = TreeBuilder()
    tb.feed(raw_html)
    tb.close()

    article = find_first(tb.root, "article")
    if article is None:
        raise RuntimeError("Could not find <article> in Go spec HTML")

    version_text, sections = extract_sections(article)
    anchors = collect_anchors(sections)

    print(f"Parsed {version_text}: {len(sections)} sections ({sum(1 for s in sections if s.level == 2)} h2, {sum(1 for s in sections if s.level == 3)} h3)")

    expected_files = {sec.rel_md for sec in sections}
    expected_files.update({"README.md", "SUMMARY.md", "GLOSSARY.md"})

    # Remove obsolete section files in en/ that are no longer part of Go 1.27 spec
    removed: list[str] = []
    for existing in list(en_dir.rglob("*.md")):
        rel = existing.relative_to(en_dir).as_posix()
        if rel not in expected_files:
            existing.unlink()
            removed.append(rel)
    for d in sorted(en_dir.rglob("*"), reverse=True):
        if d.is_dir() and not any(d.iterdir()):
            d.rmdir()
    if removed:
        print(f"Removed obsolete en/ files: {removed}")

    # Write all section files
    for sec in sections:
        out_path = en_dir / sec.rel_md
        out_path.parent.mkdir(parents=True, exist_ok=True)
        content = render_section(sec, anchors)
        out_path.write_text(content, encoding="utf-8")

    # Write en/SUMMARY.md
    (en_dir / "SUMMARY.md").write_text(render_summary(sections), encoding="utf-8")
    print(f"Wrote {len(sections)} section files and en/SUMMARY.md into {en_dir}")


if __name__ == "__main__":
    main()
