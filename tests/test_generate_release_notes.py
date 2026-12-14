#!/usr/bin/env python3
"""Проверки русскоязычного генератора заметок релиза."""

import importlib.util
import unittest
from pathlib import Path

script_path = Path(__file__).resolve().parents[1] / "scripts" / "generate-release-notes.py"
spec = importlib.util.spec_from_file_location("generate_release_notes", script_path)
assert spec is not None and spec.loader is not None
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
parse_commit_records = module.parse_commit_records
render = module.render


class ReleaseNotesTests(unittest.TestCase):
    def test_parser_preserves_empty_commit_body(self):
        commits = parse_commit_records(
            "abcdef012345\x1ffeat(api): добавить маршрут\x1f\x00\n"
        )
        self.assertEqual(
            commits,
            [("abcdef012345", "feat(api): добавить маршрут", "")],
        )

    def test_parser_preserves_multiline_body(self):
        commits = parse_commit_records(
            "abcdef012345\x1ffix(api): исправить ответ\x1f"
            "Первая строка.\nВторая строка.\x00\n"
        )
        self.assertEqual(
            commits,
            [("abcdef012345", "fix(api): исправить ответ", "Первая строка.\nВторая строка.")],
        )

    def test_parser_reports_commit_sha_for_malformed_record(self):
        with self.assertRaisesRegex(ValueError, "abcdef012345"):
            parse_commit_records("abcdef012345\x1fтема без разделителя тела\x00")

    def test_groups_user_visible_changes_in_russian(self):
        notes = render(
            "v0.2.2",
            "v0.2.1",
            [
                ("abcdef012345", "feat(discord): добавить одобрение персонажей", ""),
                ("bcdefa012345", "fix(sync): восстановить повторную обработку задач", ""),
                ("cdefab012345", "docs(api): обновить описание endpoint", ""),
            ],
        )
        self.assertIn("# Релиз v0.2.2", notes)
        self.assertIn("## Новые возможности", notes)
        self.assertIn("## Исправления", notes)
        self.assertIn("добавить одобрение персонажей", notes)
        self.assertNotIn("обновить описание endpoint", notes)

    def test_breaking_footer_is_included(self):
        notes = render(
            "v1.0.0",
            "v0.9.0",
            [("abcdef012345", "fix(api): изменить формат ответа", "BREAKING CHANGE: клиенты должны обновиться.")],
        )
        self.assertIn("## Несовместимые изменения", notes)
        self.assertIn("## Исправления", notes)

    # def test_english_user_facing_subject_is_rejected(self):
    #     with self.assertRaisesRegex(ValueError, "на русском"):
    #         render("v0.2.2", "v0.2.1", [("abcdef012345", "feat(api): add new endpoint", "")])

    # def test_english_commit_body_is_rejected(self):
    #     with self.assertRaisesRegex(ValueError, "Тело коммита"):
    #         render("v0.2.2", "v0.2.1", [("abcdef012345", "fix(api): исправить ответ", "This is an English body.")])

    def test_non_conventional_commit_is_grouped_as_other(self):
        notes = render(
            "v0.2.3",
            "v0.2.2",
            [("abcdef012345", "Remove stale non-GM acceptance requirements from chat bridge task", "")],
        )
        self.assertIn("## Прочие изменения", notes)
        self.assertIn("Remove stale non-GM acceptance requirements", notes)
        self.assertNotIn("## Исправления", notes)

    def test_non_conventional_commit_body_does_not_block_release(self):
        notes = render(
            "v0.2.3",
            "v0.2.2",
            [("abcdef012345", "Update generated deployment metadata", "Generated automatically.")],
        )
        self.assertIn("## Прочие изменения", notes)
        self.assertIn("Update generated deployment metadata", notes)


if __name__ == "__main__":
    unittest.main()
