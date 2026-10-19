#!/usr/bin/env python3
# Testy serwera MCP: wstrzyknięcie poleceń/opcji przez argumenty narzędzi odczytu (E-01).
# Uruchomienie: python3 -B -m unittest test_desktop_mcp_server  (w tym katalogu)
import os
import tempfile
import unittest

import desktop_mcp_server as m


class BezWstrzykniec(unittest.TestCase):
    def setUp(self):
        self.k = tempfile.TemporaryDirectory()
        self.addCleanup(self.k.cleanup)
        self.slad = os.path.join(self.k.name, "slad")

    def test_szukaj_nie_wykonuje_podstawien(self):
        for wzorzec in (f"`touch {self.slad}`", f"$(touch {self.slad})", f"x; touch {self.slad}"):
            m.n_szukaj(wzorzec, self.k.name)
        self.assertFalse(os.path.exists(self.slad))

    def test_szukaj_wzorzec_z_myslnikiem_to_nie_opcja(self):
        with open(os.path.join(self.k.name, "a.txt"), "w") as f:
            f.write("-f/etc/hostname\n")
        wynik = m.n_szukaj("-f/etc/hostname", self.k.name)
        self.assertIn("a.txt:1:-f/etc/hostname", wynik)

    def test_usluga_odrzuca_metaznaki(self):
        for nazwa in (f"$(touch {self.slad})", "a;b", "-x", "a b", "", "`id`"):
            with self.assertRaises(ValueError):
                m._usluga(nazwa)
        self.assertEqual(m._usluga("danaco-console.service"), "danaco-console.service")
        self.assertEqual(m._usluga("getty@tty1.service"), "getty@tty1.service")
        with self.assertRaises(ValueError):
            m.n_stan_uslugi(f"$(touch {self.slad})")
        with self.assertRaises(ValueError):
            m.n_dziennik_uslugi("a;touch x")
        self.assertFalse(os.path.exists(self.slad))

    def test_ogon_logu_nazwa_pliku_ze_znakami_specjalnymi(self):
        p = os.path.join(self.k.name, "a$(touch slad).log")
        with open(p, "w") as f:
            f.write("raz\ndwa\n")
        self.assertIn("dwa", m.n_ogon_logu(p, 1))
        self.assertFalse(os.path.exists(self.slad))


if __name__ == "__main__":
    unittest.main()
