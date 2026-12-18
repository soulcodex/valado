use std::ffi::OsStr;
use std::io::{IsTerminal, Read, Write};
use std::process::ExitCode;

use valado_typescript_collector::collect;
use valado_typescript_collector::profile::{MAX_FRAME_BYTES, MAX_REQUEST_BYTES};
use valado_typescript_collector::protocol::Request;

fn main() -> ExitCode {
    let mut arguments = std::env::args_os().skip(1);
    if arguments.next().as_deref() != Some(OsStr::new("collect")) || arguments.next().is_some() {
        return fail("usage: valado-typescript-collector collect");
    }
    if std::io::stdin().is_terminal() {
        return fail(
            "expected a JSON request on stdin, not a terminal. Run `valado check . --adapter typescript` instead of invoking the collector directly",
        );
    }
    let mut input = Vec::new();
    let limit = u64::try_from(MAX_REQUEST_BYTES + 1).unwrap_or(u64::MAX);
    if std::io::stdin()
        .take(limit)
        .read_to_end(&mut input)
        .is_err()
    {
        return fail("cannot read request");
    }
    let request = match Request::parse(&input) {
        Ok(request) => request,
        Err(error) => return fail(&error.to_string()),
    };
    let facts = match collect(&request) {
        Ok(facts) => facts,
        Err(_) => return fail("cannot read request root"),
    };
    let stdout = std::io::stdout();
    let mut output = stdout.lock();
    for frame in facts.frames() {
        let line = match serde_json::to_vec(&frame) {
            Ok(line) => line,
            Err(_) => return fail("cannot encode frame"),
        };
        if line.len() > MAX_FRAME_BYTES {
            return fail("frame exceeds the 8 MiB limit");
        }
        if output.write_all(&line).is_err() || output.write_all(b"\n").is_err() {
            return fail("cannot write frame");
        }
    }
    if output.flush().is_err() {
        return fail("cannot flush output");
    }
    ExitCode::SUCCESS
}

fn fail(message: &str) -> ExitCode {
    let _ = writeln!(std::io::stderr(), "{message}");
    ExitCode::from(2)
}
