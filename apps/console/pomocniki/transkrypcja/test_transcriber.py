#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Sprawdziany transcriber.py — mock faster_whisper zamiast prawdziwej biblioteki."""

from __future__ import annotations

import sys
import types
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import transcriber  # noqa: E402


class _MockModel:
    """Przechwytuje kwargs wołania WhisperModel zamiast ładować wagi."""

    ostatnie_kwargs: dict = {}
    ostatni_model: str = ""

    def __init__(self, model, **kwargs):
        _MockModel.ostatni_model = model
        _MockModel.ostatnie_kwargs = kwargs

    def transcribe(self, sciezka, language=None):
        info = types.SimpleNamespace(duration=1.5)
        return iter([]), info


def test_transkrybuj_woła_whispermodel_z_local_files_only(monkeypatch):
    mock = types.ModuleType("faster_whisper")
    mock.WhisperModel = _MockModel
    monkeypatch.setitem(sys.modules, "faster_whisper", mock)

    transcriber.transkrybuj(Path("nagranie.wav"), "small", "pl")

    assert _MockModel.ostatnie_kwargs.get("local_files_only") is True


def _wstaw_mock(monkeypatch):
    mock = types.ModuleType("faster_whisper")
    mock.WhisperModel = _MockModel
    monkeypatch.setitem(sys.modules, "faster_whisper", mock)


def test_katalog_z_model_bin_laduje_sie_jako_gotowy_model(monkeypatch, tmp_path):
    _wstaw_mock(monkeypatch)
    (tmp_path / "model.bin").write_bytes(b"wagi")

    transcriber.transkrybuj(Path("nagranie.wav"), "small", "pl", str(tmp_path))

    assert _MockModel.ostatni_model == str(tmp_path)
    assert _MockModel.ostatnie_kwargs.get("download_root") is None
    assert _MockModel.ostatnie_kwargs.get("local_files_only") is True


def test_katalog_bez_model_bin_zostaje_pamiecia_podreczna_modelu(monkeypatch, tmp_path):
    _wstaw_mock(monkeypatch)

    transcriber.transkrybuj(Path("nagranie.wav"), "small", "pl", str(tmp_path))

    assert _MockModel.ostatni_model == "small"
    assert _MockModel.ostatnie_kwargs.get("download_root") == str(tmp_path)
