use super::document::{self, OpenTag};

pub(super) fn skip_template(text: &str, tag: &OpenTag<'_>) -> Result<usize, usize> {
    let v_pre = has_v_pre(tag).then_some(VPreBoundary {
        name: tag.name,
        depth: 1,
    });
    let mut scanner = TemplateScanner {
        text,
        open_start: tag.start,
        template_depth: 1,
        v_pre,
    };
    scanner.scan(tag.end)
}

struct TemplateScanner<'a> {
    text: &'a str,
    open_start: usize,
    template_depth: usize,
    v_pre: Option<VPreBoundary<'a>>,
}

struct VPreBoundary<'a> {
    name: &'a str,
    depth: usize,
}

impl<'a> TemplateScanner<'a> {
    fn scan(&mut self, mut pos: usize) -> Result<usize, usize> {
        let text = self.text;
        loop {
            pos = self.scan_text(pos, self.open_start)?;
            if text[pos..].starts_with("<!--") {
                pos = document::skip_comment(text, pos)?;
                continue;
            }
            if text[pos..].starts_with("<!") || text[pos..].starts_with("<?") {
                return Err(pos);
            }
            if text[pos..].starts_with("</") {
                let (name, after) = document::closing_tag(text, pos)?;
                if let Some(next) = self.close_tag(name, after) {
                    return Ok(next);
                }
                pos = after;
                continue;
            }
            let Some(next) = text.as_bytes().get(pos + 1).copied() else {
                return Err(self.open_start);
            };
            if !next.is_ascii_alphabetic() {
                pos += 1;
                continue;
            }
            let tag = document::open_tag(text, pos)?;
            pos = self.open_tag(&tag)?;
        }
    }

    fn scan_text(&mut self, mut pos: usize, missing: usize) -> Result<usize, usize> {
        let bytes = self.text.as_bytes();
        while pos < bytes.len() {
            match bytes[pos] {
                b'<' => return Ok(pos),
                b'{' if self.v_pre.is_none() && bytes.get(pos + 1) == Some(&b'{') => {
                    pos = skip_interpolation(self.text, pos)?;
                }
                _ => pos += 1,
            }
        }
        Err(missing)
    }

    fn open_tag(&mut self, tag: &OpenTag<'a>) -> Result<usize, usize> {
        if tag.name == "template" && !tag.self_closing {
            self.template_depth += 1;
        }
        let empty = tag.self_closing || is_void_element(tag.name);
        if !empty {
            self.enter_element(tag);
        }
        if empty {
            return Ok(tag.end);
        }
        if is_raw_text(tag.name) {
            let Some((_, after)) = document::find_raw_close(self.text, tag.end, tag.name)? else {
                return Err(tag.start);
            };
            self.close_tag(tag.name, after);
            return Ok(after);
        }
        if is_rcdata(tag.name) {
            return self.scan_rcdata(tag);
        }
        Ok(tag.end)
    }

    fn enter_element(&mut self, tag: &OpenTag<'a>) {
        if let Some(boundary) = &mut self.v_pre {
            if boundary.name == tag.name {
                boundary.depth += 1;
            }
        } else if has_v_pre(tag) {
            self.v_pre = Some(VPreBoundary {
                name: tag.name,
                depth: 1,
            });
        }
    }

    fn scan_rcdata(&mut self, tag: &OpenTag<'a>) -> Result<usize, usize> {
        let text = self.text;
        let mut pos = tag.end;
        loop {
            pos = self.scan_text(pos, tag.start)?;
            if let Some(after) = raw_close_at(text, pos, tag.name)? {
                self.close_tag(tag.name, after);
                return Ok(after);
            }
            pos += 1;
        }
    }

    fn close_tag(&mut self, name: &str, after: usize) -> Option<usize> {
        if name == "template" {
            self.template_depth -= 1;
            if self.template_depth == 0 {
                return Some(after);
            }
        }
        let clear = match &mut self.v_pre {
            Some(boundary) if boundary.name == name => {
                boundary.depth -= 1;
                boundary.depth == 0
            }
            _ => false,
        };
        if clear {
            self.v_pre = None;
        }
        None
    }
}

fn skip_interpolation(text: &str, start: usize) -> Result<usize, usize> {
    let Some(relative) = text[start + 2..].find("}}") else {
        return Err(start);
    };
    Ok(start + 2 + relative + 2)
}

fn raw_close_at(text: &str, lt: usize, name: &str) -> Result<Option<usize>, usize> {
    if !text[lt..].starts_with("</") || !text[lt + 2..].starts_with(name) {
        return Ok(None);
    }
    let boundary = lt + 2 + name.len();
    let Some(byte) = text.as_bytes().get(boundary) else {
        return Ok(None);
    };
    if *byte != b'>' && !document::is_whitespace(*byte) {
        return Ok(None);
    }
    let (closing_name, after) = document::closing_tag(text, lt)?;
    Ok((closing_name == name).then_some(after))
}

fn has_v_pre(tag: &OpenTag<'_>) -> bool {
    tag.attributes
        .iter()
        .any(|attribute| attribute.name == "v-pre")
}

const VOID_ELEMENTS: [&str; 14] = [
    "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source",
    "track", "wbr",
];

fn is_void_element(name: &str) -> bool {
    VOID_ELEMENTS
        .iter()
        .any(|candidate| name.eq_ignore_ascii_case(candidate))
}

fn is_raw_text(name: &str) -> bool {
    name.eq_ignore_ascii_case("script") || name.eq_ignore_ascii_case("style")
}

fn is_rcdata(name: &str) -> bool {
    name.eq_ignore_ascii_case("title") || name.eq_ignore_ascii_case("textarea")
}
