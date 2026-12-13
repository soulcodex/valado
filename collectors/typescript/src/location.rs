use oxc_ast_visit::utf8_to_utf16::Utf8ToUtf16;

pub struct Locations {
    table: Utf8ToUtf16,
    line_starts: Vec<u32>,
    len: u32,
}

impl Locations {
    pub fn new(source: &str) -> Self {
        let table = Utf8ToUtf16::new(source);
        let mut line_starts = vec![0];
        let mut converter = table.converter();
        for (index, byte) in source.bytes().enumerate() {
            if byte == b'\n' {
                let mut offset = u32::try_from(index + 1).unwrap_or(u32::MAX);
                if let Some(converter) = converter.as_mut() {
                    converter.convert_offset(&mut offset);
                }
                line_starts.push(offset);
            }
        }
        Self {
            table,
            line_starts,
            len: u32::try_from(source.len()).unwrap_or(u32::MAX),
        }
    }

    pub fn position(&self, byte_offset: u32) -> (u32, u32) {
        let offset = byte_offset.min(self.len);
        let mut utf16_offset = offset;
        if let Some(mut converter) = self.table.converter() {
            converter.convert_offset(&mut utf16_offset);
        }
        let line_index = self
            .line_starts
            .partition_point(|start| *start <= utf16_offset);
        let line_start = self.line_starts[line_index - 1];
        (line_index as u32, utf16_offset - line_start + 1)
    }
}
