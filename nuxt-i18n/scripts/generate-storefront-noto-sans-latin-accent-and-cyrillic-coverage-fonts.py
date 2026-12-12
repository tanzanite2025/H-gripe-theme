"""Regenerate the self-hosted Noto Sans Latin-accent and Russian coverage fonts."""

import hashlib
import io
import json
from pathlib import Path

from fontTools import subset
from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont


PROJECT_ROOT = Path(__file__).resolve().parent.parent
FONT_SOURCE_PATH = PROJECT_ROOT / "fonts/source/noto-sans/NotoSans-wdth-wght.ttf"
EXPECTED_FONT_SOURCE_SHA256 = "bfb7bb691513f12e734dc346c03a03f784912432d7e3fa8e56efcf906fe86b3d"
LATIN_FONT_PATH = PROJECT_ROOT / "public/fonts/MapleUI-Latin.00af3fec5b34.woff2"
EXISTING_ACCENT_FONT_FILENAME = "MapleUI-Coverage-NotoSans-Latin-Accents.a455b7e7ac55.woff2"
EXPECTED_EXISTING_ACCENT_FONT_SHA256 = "a455b7e7ac55ddc4895257d0c01b64e8a0c641a9d3a648920a68cf1b75db6eb3"
EXISTING_ACCENT_UNICODE_RANGE = (
    "U+00C0-00C5, U+00C8-00C9, U+00CB-00CD, U+00CF, U+00D2-00D3, U+00D6, "
    "U+00D9-00DA, U+00DC, U+0116, U+011E, U+0130, U+016E, U+01D7, U+01DB, "
    "U+01FA, U+0226, U+022E, U+0300-0301, U+0307-0308, U+030A, U+1E2E, U+FE00"
)
LATIN_ACCENT_OUTPUT_PREFIX = "MapleUI-Coverage-NotoSans-Latin-Accents"
CYRILLIC_OUTPUT_PREFIX = "MapleUI-Coverage-NotoSans-Cyrillic"
OUTPUT_FONT_DIRECTORY = PROJECT_ROOT / "public/fonts"
LOCALE_SOURCE_ROOT = PROJECT_ROOT / "app/i18n"
ACCENT_LOCALES = ("pt", "tr")
CYRILLIC_LOCALES = ("ru",)


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def font_code_points(font_path: Path) -> set[int]:
    font = TTFont(font_path, recalcTimestamp=False)
    try:
        return set(font.getBestCmap())
    finally:
        font.close()


def collect_strings(value: object, strings: list[str]) -> None:
    if isinstance(value, str):
        strings.append(value)
    elif isinstance(value, dict):
        for child in value.values():
            collect_strings(child, strings)
    elif isinstance(value, list):
        for child in value:
            collect_strings(child, strings)


def collect_locale_code_points(locale: str) -> set[int]:
    locale_code_points: set[int] = set()
    locale_files = [
        LOCALE_SOURCE_ROOT / "locales" / f"{locale}.json",
        *sorted((LOCALE_SOURCE_ROOT / "messages" / locale).glob("*.json")),
        *sorted((LOCALE_SOURCE_ROOT / "page-messages").glob(f"*/{locale}.json")),
    ]

    for locale_file in locale_files:
        if not locale_file.is_file():
            continue
        messages = json.loads(locale_file.read_text(encoding="utf-8"))
        strings: list[str] = []
        collect_strings(messages, strings)
        for message in strings:
            locale_code_points.update(ord(character) for character in message)

    return locale_code_points


def unicode_range_for_code_points(code_points: set[int]) -> str:
    ranges: list[tuple[int, int]] = []
    for code_point in sorted(code_points):
        if ranges and ranges[-1][1] + 1 == code_point:
            ranges[-1] = (ranges[-1][0], code_point)
        else:
            ranges.append((code_point, code_point))

    return ", ".join(
        f"U+{start:04X}" if start == end else f"U+{start:04X}-{end:04X}"
        for start, end in ranges
    )


def parse_unicode_range_code_points(declaration: str) -> set[int]:
    code_points: set[int] = set()
    for range_declaration in declaration.split(","):
        value = range_declaration.strip().removeprefix("U+")
        start_text, separator, end_text = value.partition("-")
        start = int(start_text, 16)
        end = int(end_text, 16) if separator else start
        code_points.update(range(start, end + 1))
    return code_points


def instantiate_noto_sans_regular(source_bytes: bytes) -> TTFont:
    variable_font = TTFont(io.BytesIO(source_bytes), recalcTimestamp=False)
    axis_values = {
        axis.axisTag: axis.defaultValue
        for axis in variable_font["fvar"].axes
    }
    axis_values["wght"] = 400
    axis_values["wdth"] = 100
    return instantiateVariableFont(variable_font, axis_values, inplace=False)


def create_woff2_subset(regular_font_bytes: bytes, code_points: set[int]) -> bytes:
    font = TTFont(io.BytesIO(regular_font_bytes), recalcTimestamp=False)
    options = subset.Options()
    options.layout_features = ["*"]
    options.name_IDs = [0, 1, 2, 3, 4, 5, 6, 13, 14]
    options.notdef_glyph = True
    options.notdef_outline = True
    options.recommended_glyphs = True

    subsetter = subset.Subsetter(options=options)
    subsetter.populate(unicodes=code_points)
    subsetter.subset(font)
    font.flavor = "woff2"

    output = io.BytesIO()
    font.save(output, reorderTables=True)
    font.close()
    return output.getvalue()


def assert_coverage_font_matches_source(
    regular_font: TTFont,
    font_path: Path,
    expected_code_points: set[int],
) -> None:
    generated_font = TTFont(font_path, recalcTimestamp=False)
    actual_code_points = set(generated_font.getBestCmap())
    if actual_code_points != expected_code_points:
        missing = sorted(expected_code_points - actual_code_points)
        unexpected = sorted(actual_code_points - expected_code_points)
        generated_font.close()
        raise RuntimeError(
            "Generated Noto Sans cmap does not match the requested storefront coverage. "
            f"Missing={missing}, unexpected={unexpected}."
        )

    source_cmap = regular_font.getBestCmap()
    generated_cmap = generated_font.getBestCmap()
    source_glyph_set = regular_font.getGlyphSet()
    generated_glyph_set = generated_font.getGlyphSet()
    for code_point in expected_code_points:
        source_glyph_name = source_cmap[code_point]
        generated_glyph_name = generated_cmap[code_point]
        source_pen = DecomposingRecordingPen(source_glyph_set)
        generated_pen = DecomposingRecordingPen(generated_glyph_set)
        source_glyph_set[source_glyph_name].draw(source_pen)
        generated_glyph_set[generated_glyph_name].draw(generated_pen)
        if source_pen.value != generated_pen.value:
            generated_font.close()
            raise RuntimeError(f"Generated Noto Sans outline changed for U+{code_point:04X}.")
        if regular_font["hmtx"][source_glyph_name] != generated_font["hmtx"][generated_glyph_name]:
            generated_font.close()
            raise RuntimeError(f"Generated Noto Sans advance width changed for U+{code_point:04X}.")

    generated_font.close()


def assert_existing_accent_glyphs_match_source(
    regular_font: TTFont,
    existing_font_path: Path,
    expected_sha256: str,
) -> set[int]:
    existing_bytes = existing_font_path.read_bytes()
    existing_sha256 = sha256_bytes(existing_bytes)
    if existing_sha256 != expected_sha256:
        raise RuntimeError(
            "The existing Latin-accent coverage font changed. "
            f"Expected {expected_sha256}, found {existing_sha256}."
        )

    existing_font = TTFont(io.BytesIO(existing_bytes), recalcTimestamp=False)
    existing_cmap = existing_font.getBestCmap()
    source_cmap = regular_font.getBestCmap()
    existing_glyph_set = existing_font.getGlyphSet()
    source_glyph_set = regular_font.getGlyphSet()

    for code_point, existing_glyph_name in existing_cmap.items():
        source_glyph_name = source_cmap.get(code_point)
        if not source_glyph_name:
            existing_font.close()
            raise RuntimeError(f"The Noto Sans source is missing existing U+{code_point:04X}.")
        existing_pen = DecomposingRecordingPen(existing_glyph_set)
        source_pen = DecomposingRecordingPen(source_glyph_set)
        existing_glyph_set[existing_glyph_name].draw(existing_pen)
        source_glyph_set[source_glyph_name].draw(source_pen)
        if existing_pen.value != source_pen.value:
            existing_font.close()
            raise RuntimeError(f"Noto Sans source outline differs from the existing U+{code_point:04X} glyph.")
        if existing_font["hmtx"][existing_glyph_name] != regular_font["hmtx"][source_glyph_name]:
            existing_font.close()
            raise RuntimeError(f"Noto Sans source advance width differs for existing U+{code_point:04X}.")

    existing_code_points = set(existing_cmap)
    existing_font.close()
    return existing_code_points


def write_content_addressed_coverage_font(
    regular_font: TTFont,
    regular_font_bytes: bytes,
    filename_prefix: str,
    code_points: set[int],
) -> tuple[str, str, int]:
    output_bytes = create_woff2_subset(regular_font_bytes, code_points)
    output_sha256 = sha256_bytes(output_bytes)
    filename = f"{filename_prefix}.{output_sha256[:12]}.woff2"
    output_path = OUTPUT_FONT_DIRECTORY / filename
    output_path.write_bytes(output_bytes)
    assert_coverage_font_matches_source(regular_font, output_path, code_points)
    return filename, unicode_range_for_code_points(code_points), len(output_bytes)


def main() -> None:
    source_bytes = FONT_SOURCE_PATH.read_bytes()
    source_sha256 = sha256_bytes(source_bytes)
    if source_sha256 != EXPECTED_FONT_SOURCE_SHA256:
        raise RuntimeError(
            "The pinned Noto Sans variable source changed. "
            f"Expected {EXPECTED_FONT_SOURCE_SHA256}, found {source_sha256}."
        )

    variable_font = TTFont(io.BytesIO(source_bytes), recalcTimestamp=False)
    source_version = next(
        (
            name.toUnicode()
            for name in variable_font["name"].names
            if name.nameID == 3 and "NotoSans-Regular" in name.toUnicode()
        ),
        "",
    )
    if "2.015" not in source_version:
        variable_font.close()
        raise RuntimeError(f"Expected Noto Sans 2.015 source, found {source_version!r}.")

    regular_font = instantiate_noto_sans_regular(source_bytes)
    variable_font.close()
    regular_font_buffer = io.BytesIO()
    regular_font.save(regular_font_buffer, reorderTables=True)
    regular_font_bytes = regular_font_buffer.getvalue()

    existing_accent_path = OUTPUT_FONT_DIRECTORY / EXISTING_ACCENT_FONT_FILENAME
    existing_accent_code_points = assert_existing_accent_glyphs_match_source(
        regular_font,
        existing_accent_path,
        EXPECTED_EXISTING_ACCENT_FONT_SHA256,
    )

    base_code_points = font_code_points(LATIN_FONT_PATH)
    for cjk_font_path in sorted(OUTPUT_FONT_DIRECTORY.glob("MapleUI-CJK-*.woff2")):
        base_code_points.update(font_code_points(cjk_font_path))

    locale_accent_code_points: set[int] = set()
    for locale in ACCENT_LOCALES:
        locale_accent_code_points.update(collect_locale_code_points(locale))
    extra_accent_code_points = locale_accent_code_points - base_code_points - existing_accent_code_points

    russian_code_points = collect_locale_code_points("ru") - base_code_points
    unsupported_accent = sorted(extra_accent_code_points - set(regular_font.getBestCmap()))
    unsupported_cyrillic = sorted(russian_code_points - set(regular_font.getBestCmap()))
    unsupported_code_points = sorted(set(unsupported_accent + unsupported_cyrillic))
    if unsupported_code_points:
        formatted = ", ".join(f"U+{code_point:04X}" for code_point in unsupported_code_points)
        raise RuntimeError(f"Noto Sans 2.015 cannot cover required locale characters: {formatted}.")

    cyrillic_code_points = {0x0401, 0x0419}
    if russian_code_points != cyrillic_code_points:
        formatted = ", ".join(f"U+{code_point:04X}" for code_point in sorted(russian_code_points))
        raise RuntimeError(
            "Russian coverage needs review because its required non-Maple characters changed: "
            f"{formatted}."
        )

    updated_accent_code_points = existing_accent_code_points | extra_accent_code_points
    updated_accent_unicode_code_points = (
        parse_unicode_range_code_points(EXISTING_ACCENT_UNICODE_RANGE)
        | extra_accent_code_points
    )
    accent_filename, accent_unicode_range, accent_bytes = write_content_addressed_coverage_font(
        regular_font,
        regular_font_bytes,
        LATIN_ACCENT_OUTPUT_PREFIX,
        updated_accent_code_points,
    )
    accent_unicode_range = unicode_range_for_code_points(updated_accent_unicode_code_points)
    cyrillic_filename, cyrillic_unicode_range, cyrillic_bytes = write_content_addressed_coverage_font(
        regular_font,
        regular_font_bytes,
        CYRILLIC_OUTPUT_PREFIX,
        cyrillic_code_points,
    )
    regular_font.close()

    if existing_accent_path.exists() and existing_accent_path.name != accent_filename:
        if sha256_bytes(existing_accent_path.read_bytes()) != EXPECTED_EXISTING_ACCENT_FONT_SHA256:
            raise RuntimeError(f"Refusing to remove a modified coverage font: {existing_accent_path}.")
        existing_accent_path.unlink()

    print(
        f"Generated {accent_filename} ({accent_bytes} bytes, "
        f"{len(updated_accent_code_points)} code points)."
    )
    print(f"Latin accent unicode-range: {accent_unicode_range}")
    print(
        f"Generated {cyrillic_filename} ({cyrillic_bytes} bytes, "
        f"{len(cyrillic_code_points)} code points)."
    )
    print(f"Russian Cyrillic unicode-range: {cyrillic_unicode_range}")


if __name__ == "__main__":
    main()
