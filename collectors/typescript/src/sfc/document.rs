pub(super) struct Attribute<'a> {
    pub name: &'a str,
    pub name_start: usize,
    pub value: Option<Value<'a>>,
}

pub(super) struct Value<'a> {
    pub text: &'a str,
    pub start: usize,
}

pub(super) struct OpenTag<'a> {
    pub name: &'a str,
    pub start: usize,
    pub end: usize,
    pub self_closing: bool,
    pub attributes: Vec<Attribute<'a>>,
}

struct ParsedValue<'a> {
    value: Value<'a>,
    next: usize,
}

struct ParsedAttribute<'a> {
    attribute: Attribute<'a>,
    next: usize,
}

pub(super) fn open_tag(text: &str, lt: usize) -> Result<OpenTag<'_>, usize> {
    let bytes = text.as_bytes();
    if bytes.get(lt) != Some(&b'<') || !bytes.get(lt + 1).is_some_and(u8::is_ascii_alphabetic) {
        return Err(lt);
    }
    let mut pos = lt + 2;
    while bytes
        .get(pos)
        .is_some_and(|byte| byte.is_ascii_alphanumeric() || *byte == b'-')
    {
        pos += 1;
    }
    let name = &text[lt + 1..pos];
    if !bytes
        .get(pos)
        .is_some_and(|byte| *byte == b'>' || *byte == b'/' || is_whitespace(*byte))
    {
        return Err(pos);
    }
    let mut attributes = Vec::new();
    loop {
        pos = skip_whitespace(text, pos);
        let Some(&byte) = bytes.get(pos) else {
            return Err(lt);
        };
        if byte == b'>' {
            return Ok(OpenTag {
                name,
                start: lt,
                end: pos + 1,
                self_closing: false,
                attributes,
            });
        }
        if byte == b'/' {
            if bytes.get(pos + 1) == Some(&b'>') {
                return Ok(OpenTag {
                    name,
                    start: lt,
                    end: pos + 2,
                    self_closing: true,
                    attributes,
                });
            }
            return Err(pos);
        }
        let parsed = parse_attribute(text, pos)?;
        pos = parsed.next;
        attributes.push(parsed.attribute);
    }
}

fn parse_attribute(text: &str, start: usize) -> Result<ParsedAttribute<'_>, usize> {
    let bytes = text.as_bytes();
    if !bytes.get(start).is_some_and(|byte| valid_name_byte(*byte)) {
        return Err(start);
    }
    let mut pos = start + 1;
    while bytes.get(pos).is_some_and(|byte| valid_name_byte(*byte)) {
        pos += 1;
    }
    let name = &text[start..pos];
    let option = skip_whitespace(text, pos);
    if bytes.get(option) != Some(&b'=') {
        return Ok(ParsedAttribute {
            attribute: Attribute {
                name,
                name_start: start,
                value: None,
            },
            next: pos,
        });
    }
    let value_start = skip_whitespace(text, option + 1);
    let parsed = parse_value(text, value_start, start)?;
    Ok(ParsedAttribute {
        attribute: Attribute {
            name,
            name_start: start,
            value: Some(parsed.value),
        },
        next: parsed.next,
    })
}

fn valid_name_byte(byte: u8) -> bool {
    byte >= 0x80
        || (byte > 0x20
            && byte != 0x7f
            && !matches!(byte, b'<' | b'>' | b'/' | b'=' | b'"' | b'\'' | b'`'))
}

fn parse_value(text: &str, start: usize, attribute_start: usize) -> Result<ParsedValue<'_>, usize> {
    let Some(&first) = text.as_bytes().get(start) else {
        return Err(attribute_start);
    };
    if first == b'"' || first == b'\'' {
        let content_start = start + 1;
        let Some(relative) = text[content_start..].find(char::from(first)) else {
            return Err(start);
        };
        let end = content_start + relative;
        return Ok(ParsedValue {
            value: Value {
                text: &text[content_start..end],
                start: content_start,
            },
            next: end + 1,
        });
    }
    if first == b'>' || is_whitespace(first) {
        return Err(start);
    }
    let bytes = text.as_bytes();
    let mut end = start;
    while let Some(&byte) = bytes.get(end) {
        if is_whitespace(byte) || matches!(byte, b'>' | b'<' | b'"' | b'\'' | b'=' | b'`') {
            break;
        }
        if byte < 0x20 || byte == 0x7f {
            return Err(end);
        }
        end += 1;
    }
    Ok(ParsedValue {
        value: Value {
            text: &text[start..end],
            start,
        },
        next: end,
    })
}

pub(super) fn closing_tag(text: &str, lt: usize) -> Result<(&str, usize), usize> {
    let bytes = text.as_bytes();
    if bytes.get(lt..lt + 2) != Some(b"</") {
        return Err(lt);
    }
    let name_start = lt + 2;
    if !bytes.get(name_start).is_some_and(u8::is_ascii_alphabetic) {
        return Err(lt);
    }
    let mut pos = name_start + 1;
    while bytes
        .get(pos)
        .is_some_and(|byte| byte.is_ascii_alphanumeric() || *byte == b'-')
    {
        pos += 1;
    }
    let Some(&after) = bytes.get(pos) else {
        return Err(lt);
    };
    if after != b'>' && !is_whitespace(after) {
        return Err(lt);
    }
    let cursor = skip_whitespace(text, pos);
    if bytes.get(cursor) != Some(&b'>') {
        return Err(lt);
    }
    Ok((&text[name_start..pos], cursor + 1))
}

pub(super) fn find_raw_close(
    text: &str,
    from: usize,
    name: &str,
) -> Result<Option<(usize, usize)>, usize> {
    let bytes = text.as_bytes();
    let mut search = from;
    while let Some(relative) = text[search..].find("</") {
        let lt = search + relative;
        let after_prefix = lt + 2;
        if text[after_prefix..].starts_with(name) {
            let boundary = after_prefix + name.len();
            if bytes
                .get(boundary)
                .is_some_and(|byte| *byte == b'>' || is_whitespace(*byte))
            {
                let (closing_name, after) = closing_tag(text, lt)?;
                if closing_name == name {
                    return Ok(Some((lt, after)));
                }
            }
        }
        search = lt + 2;
    }
    Ok(None)
}

pub(super) fn skip_comment(text: &str, lt: usize) -> Result<usize, usize> {
    if !text.get(lt..).is_some_and(|rest| rest.starts_with("<!--")) {
        return Err(lt);
    }
    let Some(relative) = text[lt + 4..].find("-->") else {
        return Err(lt);
    };
    Ok(lt + 4 + relative + 3)
}

pub(super) fn skip_whitespace(text: &str, mut pos: usize) -> usize {
    while text
        .as_bytes()
        .get(pos)
        .is_some_and(|byte| is_whitespace(*byte))
    {
        pos += 1;
    }
    pos
}

pub(super) fn is_whitespace(byte: u8) -> bool {
    matches!(byte, b' ' | b'\t' | b'\n' | b'\r' | 0x0c)
}
