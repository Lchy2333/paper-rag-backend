import sys
import unittest
from types import SimpleNamespace
from unittest.mock import MagicMock, patch

from g0_check import Report, check_chunks, table_match_text


class TableMatchTest(unittest.TestCase):
    def test_empty_cells_and_literal_pipe(self):
        table = "| n | N (kN)\nMode A | 0.12 | 282\n" + r"A \| B | 0.24 |"
        self.assertEqual(table_match_text(table), r"nN(kN)ModeA0.12282A\|B0.24")

    def test_reject_non_table_shapes(self):
        for content in (
            "a | b",
            "a | b\nordinary paragraph",
            "a | b | c\nx | y",
            "a|b\nx|y",
        ):
            with self.subTest(content=content):
                self.assertIsNone(table_match_text(content))

    def test_chunk_status_only_ignores_separators_inside_one_table(self):
        conn = MagicMock()
        cursor = conn.cursor.return_value.__enter__.return_value
        cursor.fetchone.return_value = ("doc-id",)
        cursor.fetchall.return_value = [
            (1, 0, "正文 a | b 保留"),
            (1, 1, "L (mm) | n | N (kN)\n1800 | 0.12 | 282"),
            (1, 2, "Note | Code\nNext | 3"),
            (2, 3, "cross page start "),
            (3, 4, "cross page end"),
        ]
        facts = {
            "table": {"doc": "R10", "page": 1, "quote": "L (mm) n N (kN) 1800 0.12 282"},
            "literal": {"doc": "R10", "page": 1, "quote": "正文 a | b 保留"},
            "prose": {"doc": "R10", "page": 1, "quote": "正文 ab 保留"},
            "two_tables": {"doc": "R10", "page": 1, "quote": "0.12 282 Note Code"},
            "split": {"doc": "R10", "page": 2, "quote": "start cross page end"},
        }
        report = Report()
        database = SimpleNamespace(connect=MagicMock(return_value=conn))
        with patch.dict(sys.modules, {"psycopg2": database}):
            stats = check_chunks(facts, {"R10": {"filename": "paper.pdf"}}, report, "test-dsn")

        self.assertEqual(stats, {"OK": 2, "SPLIT": 1, "MISSING": 2})
        self.assertEqual([message.split(":")[0] for message in report.errors],
                         ["chunks/prose", "chunks/two_tables"])
        self.assertEqual([message.split(":")[0] for message in report.warns], ["chunks/split"])
        conn.close.assert_called_once_with()
