#!/usr/bin/env python3
"""Apply and validate Terraform Registry subcategory frontmatter on generated docs.

`tfplugindocs generate` renders an empty `subcategory` for every resource and
data source. This script updates the generated frontmatter in `docs/` so the
Terraform Registry sidebar groups pages by domain. It also validates that every
resource and data source has an example file under `examples/`.

Usage:
    python3 tools/apply_doc_subcategories.py          # rewrite docs/
    python3 tools/apply_doc_subcategories.py --check  # verify without writing
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

CATEGORY_WORKSPACE = "Workspace & Teams"
CATEGORY_SPACES = "Spaces"
CATEGORY_FOLDERS_LISTS = "Folders & Lists"
CATEGORY_TASKS = "Tasks"
CATEGORY_COMMUNICATION = "Communication"
CATEGORY_WEBHOOKS = "Webhooks"
CATEGORY_VIEWS = "Views"
CATEGORY_GOALS = "Goals & OKRs"
CATEGORY_TIME = "Time Tracking"
CATEGORY_ACCESS = "Access & Governance"

SUBCATEGORIES = {
    "resources": {
        "chat_channel": CATEGORY_COMMUNICATION,
        "checklist_item": CATEGORY_TASKS,
        "comment_reply": CATEGORY_COMMUNICATION,
        "folder": CATEGORY_FOLDERS_LISTS,
        "folder_guest": CATEGORY_ACCESS,
        "folder_view": CATEGORY_VIEWS,
        "folderless_list": CATEGORY_FOLDERS_LISTS,
        "goal": CATEGORY_GOALS,
        "key_result": CATEGORY_GOALS,
        "list": CATEGORY_FOLDERS_LISTS,
        "list_comment": CATEGORY_COMMUNICATION,
        "list_guest": CATEGORY_ACCESS,
        "list_task": CATEGORY_TASKS,
        "list_view": CATEGORY_VIEWS,
        "space": CATEGORY_SPACES,
        "space_tag": CATEGORY_SPACES,
        "space_view": CATEGORY_VIEWS,
        "task": CATEGORY_TASKS,
        "task_checklist": CATEGORY_TASKS,
        "task_comment": CATEGORY_COMMUNICATION,
        "task_custom_field": CATEGORY_TASKS,
        "task_dependency": CATEGORY_TASKS,
        "task_guest": CATEGORY_ACCESS,
        "task_link": CATEGORY_TASKS,
        "task_tag": CATEGORY_TASKS,
        "task_time": CATEGORY_TIME,
        "team_guest": CATEGORY_ACCESS,
        "team_user": CATEGORY_ACCESS,
        "time_entry": CATEGORY_TIME,
        "user_group": CATEGORY_ACCESS,
        "view": CATEGORY_VIEWS,
        "view_comment": CATEGORY_COMMUNICATION,
        "webhook": CATEGORY_WEBHOOKS,
    },
    "data-sources": {
        "accessible_custom_fields": CATEGORY_ACCESS,
        "audit_logs": CATEGORY_ACCESS,
        "authorized_teams": CATEGORY_WORKSPACE,
        "authorized_user": CATEGORY_WORKSPACE,
        "bulk_time_in_status": CATEGORY_TIME,
        "chat_view_comments": CATEGORY_COMMUNICATION,
        "custom_items": CATEGORY_ACCESS,
        "custom_roles": CATEGORY_ACCESS,
        "filtered_team_tasks": CATEGORY_TASKS,
        "folder": CATEGORY_FOLDERS_LISTS,
        "folder_available_fields": CATEGORY_FOLDERS_LISTS,
        "folder_templates": CATEGORY_FOLDERS_LISTS,
        "folder_views": CATEGORY_VIEWS,
        "folderless_lists": CATEGORY_FOLDERS_LISTS,
        "folders": CATEGORY_FOLDERS_LISTS,
        "goal": CATEGORY_GOALS,
        "goals": CATEGORY_GOALS,
        "guest": CATEGORY_ACCESS,
        "list": CATEGORY_FOLDERS_LISTS,
        "list_comments": CATEGORY_COMMUNICATION,
        "list_members": CATEGORY_FOLDERS_LISTS,
        "list_templates": CATEGORY_FOLDERS_LISTS,
        "list_views": CATEGORY_VIEWS,
        "lists": CATEGORY_FOLDERS_LISTS,
        "running_time_entry": CATEGORY_TIME,
        "shared_hierarchy": CATEGORY_ACCESS,
        "space": CATEGORY_SPACES,
        "space_available_fields": CATEGORY_SPACES,
        "space_tags": CATEGORY_SPACES,
        "space_views": CATEGORY_VIEWS,
        "spaces": CATEGORY_SPACES,
        "task": CATEGORY_TASKS,
        "task_comments": CATEGORY_COMMUNICATION,
        "task_members": CATEGORY_TASKS,
        "task_templates": CATEGORY_TASKS,
        "task_time_in_status": CATEGORY_TIME,
        "tasks": CATEGORY_TASKS,
        "team_available_fields": CATEGORY_WORKSPACE,
        "team_views": CATEGORY_VIEWS,
        "threaded_comments": CATEGORY_COMMUNICATION,
        "time_entries": CATEGORY_TIME,
        "time_entry": CATEGORY_TIME,
        "time_entry_history": CATEGORY_TIME,
        "time_entry_tags": CATEGORY_TIME,
        "tracked_time": CATEGORY_TIME,
        "user": CATEGORY_ACCESS,
        "user_groups": CATEGORY_ACCESS,
        "view": CATEGORY_VIEWS,
        "view_tasks": CATEGORY_VIEWS,
        "webhooks": CATEGORY_WEBHOOKS,
        "workspace_plan": CATEGORY_WORKSPACE,
        "workspace_seats": CATEGORY_WORKSPACE,
    },
}

# Association resources post/delete a relationship and have no import support.
NO_IMPORT_RESOURCES = {
    "folder_guest",
    "list_guest",
    "list_task",
    "task_custom_field",
    "task_dependency",
    "task_guest",
    "task_link",
    "task_tag",
}

SUBCATEGORY_RE = re.compile(r'(?m)^subcategory:\s*".*"$')


def rewrite_subcategory(content: str, subcategory: str) -> tuple[str, bool]:
    desired = f'subcategory: "{subcategory}"'
    if not content.startswith("---\n"):
        return content, False
    parts = content.split("---\n", 2)
    if len(parts) < 3:
        return content, False
    frontmatter, body = parts[1], parts[2]
    if SUBCATEGORY_RE.search(frontmatter):
        new_frontmatter = SUBCATEGORY_RE.sub(lambda _: desired, frontmatter, count=1)
    else:
        new_frontmatter = frontmatter.rstrip("\n") + "\n" + desired + "\n"
    updated = f"---\n{new_frontmatter}---\n{body}"
    return updated, updated != content


def process_docs(root: Path, check: bool) -> int:
    issues: list[str] = []
    updated = 0
    out_of_date: list[str] = []

    for kind, mapping in SUBCATEGORIES.items():
        docs_dir = root / "docs" / kind
        if not docs_dir.is_dir():
            issues.append(f"missing docs directory: {docs_dir}")
            continue

        existing = {p.stem for p in docs_dir.glob("*.md")}
        for name in sorted(existing - set(mapping)):
            issues.append(f"doc has no subcategory mapping: docs/{kind}/{name}.md")
        for name in sorted(set(mapping) - existing):
            issues.append(f"subcategory mapping has no doc: docs/{kind}/{name}.md")

        for name, subcategory in sorted(mapping.items()):
            path = docs_dir / f"{name}.md"
            if not path.exists():
                continue
            raw = path.read_text()
            updated_text, changed = rewrite_subcategory(raw, subcategory)
            if changed:
                if check:
                    out_of_date.append(f"docs/{kind}/{name}.md")
                else:
                    path.write_text(updated_text)
                    updated += 1

            # Registry example checks.
            if kind == "resources":
                example = root / "examples" / "resources" / f"clickup_{name}" / "resource.tf"
                if not example.is_file():
                    issues.append(f"missing example: {example}")
                import_sh = root / "examples" / "resources" / f"clickup_{name}" / "import.sh"
                if name not in NO_IMPORT_RESOURCES and not import_sh.is_file():
                    issues.append(f"missing import example: {import_sh}")
            else:
                example = root / "examples" / "data-sources" / f"clickup_{name}" / "data-source.tf"
                if not example.is_file():
                    issues.append(f"missing example: {example}")

    for resource in sorted(NO_IMPORT_RESOURCES):
        import_sh = root / "examples" / "resources" / f"clickup_{resource}" / "import.sh"
        if import_sh.exists():
            issues.append(f"association resource should not have an import example: {import_sh}")

    if out_of_date:
        issues.append("docs with outdated subcategory frontmatter: " + ", ".join(out_of_date))

    for issue in issues:
        print(f"error: {issue}", file=sys.stderr)

    if not check:
        print(f"Updated subcategory frontmatter in {updated} doc file(s).")

    return 1 if issues else 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--check",
        action="store_true",
        help="verify docs and examples without writing files",
    )
    parser.add_argument("--root", default=".", help="provider repository root")
    args = parser.parse_args()
    return process_docs(Path(args.root), args.check)


if __name__ == "__main__":
    raise SystemExit(main())
