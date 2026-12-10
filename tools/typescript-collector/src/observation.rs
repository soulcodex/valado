use std::collections::{BTreeMap, BTreeSet};
use std::io;
use std::path::{Path, PathBuf};
use std::sync::{Arc, Mutex};

use oxc_resolver::{FileMetadata, FileSystem, FileSystemOs, ResolveError};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Meta {
    File,
    Directory,
    Symlink,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum EntryKind {
    File,
    Directory,
    Symlink,
    Other,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct DirectoryEntry {
    pub name: String,
    pub kind: EntryKind,
}

#[derive(Clone, Default)]
pub struct Observations {
    pub files: BTreeMap<PathBuf, Vec<u8>>,
    pub metadata: BTreeMap<PathBuf, Meta>,
    pub links: BTreeMap<PathBuf, PathBuf>,
    pub real: BTreeMap<PathBuf, PathBuf>,
    pub missing: BTreeSet<PathBuf>,
    pub directories: BTreeMap<PathBuf, Vec<DirectoryEntry>>,
}

#[derive(Clone, Default)]
pub struct Log(Arc<Mutex<Observations>>);

impl Log {
    fn with<R>(&self, action: impl FnOnce(&mut Observations) -> R) -> R {
        let mut observations = self
            .0
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner);
        action(&mut observations)
    }

    pub fn snapshot(&self) -> Observations {
        self.with(|observations| observations.clone())
    }

    fn record_read(&self, path: &Path, bytes: &[u8]) {
        self.with(|observations| {
            observations
                .files
                .insert(path.to_path_buf(), bytes.to_vec());
        });
    }

    fn record_metadata(&self, path: &Path, meta: Meta) {
        self.with(|observations| {
            observations.metadata.insert(path.to_path_buf(), meta);
        });
    }

    fn record_link(&self, path: &Path, target: &Path) {
        self.with(|observations| {
            observations
                .links
                .insert(path.to_path_buf(), target.to_path_buf());
        });
    }

    fn record_real(&self, path: &Path, real: &Path) {
        self.with(|observations| {
            observations
                .real
                .insert(path.to_path_buf(), real.to_path_buf());
        });
    }

    fn record_missing(&self, path: &Path, error: &io::Error) {
        if error.kind() == io::ErrorKind::NotFound {
            self.with(|observations| {
                observations.missing.insert(path.to_path_buf());
            });
        }
    }

    fn record_directory(&self, path: &Path, entries: Vec<DirectoryEntry>) {
        self.with(|observations| {
            observations.directories.insert(path.to_path_buf(), entries);
        });
    }
}

#[derive(Clone)]
pub struct ObservedFs {
    inner: FileSystemOs,
    log: Log,
}

impl ObservedFs {
    pub fn with_log(log: Log) -> Self {
        Self {
            inner: FileSystemOs,
            log,
        }
    }

    pub fn read_bytes(&self, path: &Path) -> io::Result<Vec<u8>> {
        let bytes = self.inner.read(path);
        match &bytes {
            Ok(bytes) => self.log.record_read(path, bytes),
            Err(error) => self.log.record_missing(path, error),
        }
        bytes
    }

    pub fn record_directory(&self, path: &Path, entries: Vec<DirectoryEntry>) {
        self.log.record_directory(path, entries);
    }

    pub fn observe_symlink(&self, path: &Path) -> Option<PathBuf> {
        let metadata = self.symlink_metadata(path).ok()?;
        if !metadata.is_symlink() {
            return None;
        }
        self.read_link(path).ok()
    }
}

impl FileSystem for ObservedFs {
    fn new() -> Self {
        Self {
            inner: FileSystemOs,
            log: Log::default(),
        }
    }

    fn read(&self, path: &Path) -> io::Result<Vec<u8>> {
        let bytes = self.inner.read(path);
        match &bytes {
            Ok(bytes) => self.log.record_read(path, bytes),
            Err(error) => self.log.record_missing(path, error),
        }
        bytes
    }

    fn read_to_string(&self, path: &Path) -> io::Result<String> {
        let text = self.inner.read_to_string(path);
        match &text {
            Ok(text) => self.log.record_read(path, text.as_bytes()),
            Err(error) => self.log.record_missing(path, error),
        }
        text
    }

    fn metadata(&self, path: &Path) -> io::Result<FileMetadata> {
        let result = self.inner.metadata(path);
        match &result {
            Ok(meta) => self.log.record_metadata(path, meta_kind(meta)),
            Err(error) => self.log.record_missing(path, error),
        }
        result
    }

    fn symlink_metadata(&self, path: &Path) -> io::Result<FileMetadata> {
        let result = self.inner.symlink_metadata(path);
        match &result {
            Ok(meta) => self.log.record_metadata(path, meta_kind(meta)),
            Err(error) => self.log.record_missing(path, error),
        }
        result
    }

    fn read_link(&self, path: &Path) -> Result<PathBuf, ResolveError> {
        let result = self.inner.read_link(path);
        match &result {
            Ok(target) => self.log.record_link(path, target),
            Err(error) => {
                if let ResolveError::IOError(inner) = error {
                    let io_error: io::Error = inner.clone().into();
                    self.log.record_missing(path, &io_error);
                }
            }
        }
        result
    }

    fn canonicalize(&self, path: &Path) -> io::Result<PathBuf> {
        let result = self.inner.canonicalize(path);
        match &result {
            Ok(real) => self.log.record_real(path, real),
            Err(error) => self.log.record_missing(path, error),
        }
        result
    }
}

fn meta_kind(meta: &FileMetadata) -> Meta {
    if meta.is_symlink() {
        Meta::Symlink
    } else if meta.is_dir() {
        Meta::Directory
    } else {
        Meta::File
    }
}
