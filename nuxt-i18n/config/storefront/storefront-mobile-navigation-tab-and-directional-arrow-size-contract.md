# Storefront Mobile Navigation Tab and Directional Arrow Size Contract

This contract covers the mobile storefront navigation dialog and shared circular previous and next controls.

## Directional arrow buttons

At viewport widths up to 767 CSS pixels, circular previous and next buttons use a 40px diameter. The source of truth is `--tz-mobile-directional-arrow-button-size` in `nuxt-i18n/app/assets/css/tailwind.css`.

The shared `.tz-directional-arrow` control and other circular previous and next controls must use this token for their mobile width and height. Component styles may set position, color, and icon appearance. They must not reduce the mobile button diameter.

Desktop controls keep their existing component and size variant rules.

## Navigation tabs and category cards

The two shop tabs use single-line labels. The tab list scrolls horizontally when the labels need more space than the drawer provides.

On mobile, category page numbers are hidden. The previous and next buttons sit over the left and right sides of the category image. The homepage and mobile navigation dialog use the same layout.

## Verification basis

The 40px size was checked at a 412 × 915 CSS pixel viewport with a device pixel ratio of 2.625. Navigation controls were checked at 320, 360, 390, 412, 480, and 534 CSS pixel widths. The longer French shop tab labels remained on one line and scrolled horizontally when needed. These checks used browser device emulation.
