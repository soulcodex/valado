"""Resolve the reachable collector Cargo graph and its normal, build, and proc-macro roles."""

from __future__ import annotations

from release_contract import require_table, require_table_list
from verification_support import fail


def metadata_packages(metadata: dict[str, object]) -> dict[str, dict[str, object]]:
    packages: dict[str, dict[str, object]] = {}
    for entry in require_table_list(metadata.get("packages"), "Cargo metadata packages"):
        package = require_table(entry, "Cargo metadata package")
        identifier = package.get("id")
        if not isinstance(identifier, str):
            fail("Cargo metadata package has no string ID")
        packages[identifier] = package
    return packages


def resolve_graph(
    metadata: dict[str, object],
) -> tuple[str, dict[str, dict[str, object]], dict[str, dict[str, object]]]:
    packages = metadata_packages(metadata)
    resolve = require_table(metadata.get("resolve"), "Cargo metadata resolve")
    root = resolve.get("root")
    if not isinstance(root, str) or root not in packages:
        fail("Cargo metadata resolve has no valid root package")
    nodes: dict[str, dict[str, object]] = {}
    for entry in require_table_list(resolve.get("nodes"), "Cargo metadata resolve nodes"):
        node = require_table(entry, "Cargo metadata resolve node")
        identifier = node.get("id")
        if not isinstance(identifier, str):
            fail("Cargo metadata resolve node has no string ID")
        nodes[identifier] = node
    return root, packages, nodes


def dependency_kinds(dependency: dict[str, object]) -> set[str]:
    kinds: set[str] = set()
    for entry in require_table_list(dependency.get("dep_kinds"), "Cargo dependency kinds"):
        table = require_table(entry, "Cargo dependency kind")
        value = table.get("kind")
        kinds.add(value if isinstance(value, str) else "normal")
    kinds.discard("dev")
    return kinds


def traversal_roles(
    root: str,
    packages: dict[str, dict[str, object]],
    nodes: dict[str, dict[str, object]],
) -> dict[str, set[str]]:
    roles: dict[str, set[str]] = {}
    expanded: set[str] = set()
    pending: list[tuple[str, set[str]]] = [(root, set())]
    while pending:
        identifier, incoming = pending.pop()
        package = packages.get(identifier)
        node = nodes.get(identifier)
        if package is None or node is None:
            fail(f"Cargo metadata resolve target is missing: {identifier}")
        roles.setdefault(identifier, set()).update(incoming)
        if identifier in expanded:
            continue
        expanded.add(identifier)
        for entry in require_table_list(node.get("deps"), "Cargo metadata dependencies"):
            dependency = require_table(entry, "Cargo metadata dependency")
            target = dependency.get("pkg")
            if not isinstance(target, str):
                fail("Cargo metadata dependency has no package ID")
            kinds = dependency_kinds(dependency)
            if kinds:
                pending.append((target, kinds))
    return roles


def add_proc_macro_roles(
    roles: dict[str, set[str]],
    packages: dict[str, dict[str, object]],
    root: str,
) -> None:
    for identifier, package_roles in roles.items():
        if identifier == root:
            continue
        for target in require_table_list(packages[identifier].get("targets"), "Cargo targets"):
            table = require_table(target, "Cargo target")
            if "proc-macro" in require_table_list(table.get("kind"), "Cargo target kind"):
                package_roles.add("proc-macro")
                break


def node_features(nodes: dict[str, dict[str, object]]) -> dict[str, list[str]]:
    features: dict[str, list[str]] = {}
    for identifier, node in nodes.items():
        features[identifier] = [
            str(feature)
            for feature in require_table_list(node.get("features"), "Cargo package features")
        ]
    return features


def reached_packages(
    metadata: dict[str, object],
) -> tuple[dict[str, dict[str, object]], dict[str, set[str]], dict[str, list[str]]]:
    root, packages, nodes = resolve_graph(metadata)
    roles = traversal_roles(root, packages, nodes)
    add_proc_macro_roles(roles, packages, root)
    return packages, roles, node_features(nodes)
