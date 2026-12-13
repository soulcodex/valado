use std::error::Error;
use std::fmt;
use std::path::{Component, PathBuf};

use serde::{Deserialize, Serialize};

use crate::profile::{MAX_REQUEST_BYTES, PROFILE, PROTOCOL};

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Request {
    pub schema: String,
    pub profile: String,
    pub root: PathBuf,
    pub projects: Vec<PathBuf>,
}

impl Request {
    pub fn parse(bytes: &[u8]) -> Result<Self, RequestError> {
        if bytes.len() > MAX_REQUEST_BYTES {
            return Err(RequestError::TooLarge);
        }
        let request = serde_json::from_slice::<Self>(bytes).map_err(|_| RequestError::Malformed)?;
        if request.schema != PROTOCOL {
            return Err(RequestError::UnsupportedSchema(request.schema));
        }
        if request.profile != PROFILE {
            return Err(RequestError::UnsupportedProfile(request.profile));
        }
        if request.projects.is_empty() {
            return Err(RequestError::MissingProjects);
        }
        if !request.root.is_absolute() {
            return Err(RequestError::NonAbsoluteRoot);
        }
        if request.projects.iter().any(|project| {
            project.as_os_str().is_empty()
                || project.is_absolute()
                || project
                    .components()
                    .any(|part| matches!(part, Component::CurDir | Component::ParentDir))
        }) {
            return Err(RequestError::InvalidProject);
        }
        Ok(request)
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum RequestError {
    TooLarge,
    Malformed,
    UnsupportedSchema(String),
    UnsupportedProfile(String),
    MissingProjects,
    NonAbsoluteRoot,
    InvalidProject,
}

impl fmt::Display for RequestError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::TooLarge => formatter.write_str("request exceeds the 1 MiB limit"),
            Self::Malformed => formatter.write_str("malformed request"),
            Self::UnsupportedSchema(schema) => write!(formatter, "unsupported schema: {schema}"),
            Self::UnsupportedProfile(profile) => {
                write!(formatter, "unsupported profile: {profile}")
            }
            Self::MissingProjects => formatter.write_str("request has no projects"),
            Self::NonAbsoluteRoot => formatter.write_str("request root is not absolute"),
            Self::InvalidProject => formatter.write_str("project is not root-relative"),
        }
    }
}

impl Error for RequestError {}
