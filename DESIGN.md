---
name: Jobbi
description: The resume tailor that won't lie for you, in a warm, calm card app where the only bright thing is your next step.
colors:
  ground: "#FBEFE6"
  card: "#FFFFFF"
  soft: "#F8EBE1"
  line: "#EFDFD2"
  ink: "#2B2118"
  ink-2: "#6E5D50"
  ink-3: "#7A6859"
  ink-inset: "#4F4136"
  action: "#FF5A36"
  action-ink: "#2B2118"
  good: "#2A6E43"
  good-soft: "#E3F2E8"
  warn: "#9A5B00"
  warn-soft: "#FFF0D6"
  bad: "#B3261E"
  bad-soft: "#FDE7E4"
  miss-dash: "#D6BFAE"
  paper: "#FFFFFF"
  paper-ink: "#111111"
  paper-edge: "#E8DCD2"
  reworded: "#FFF3C4"
typography:
  display:
    fontFamily: "Nunito Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "36px"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "Nunito Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "28px"
    fontWeight: 800
    lineHeight: 1.3
    letterSpacing: "-0.015em"
  title:
    fontFamily: "Nunito Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "21px"
    fontWeight: 800
    lineHeight: 1.25
    letterSpacing: "-0.01em"
  card-title:
    fontFamily: "Nunito Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "17px"
    fontWeight: 800
    lineHeight: 1.3
    letterSpacing: "-0.005em"
  body:
    fontFamily: "Nunito Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.55
  hint:
    fontFamily: "Nunito Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.55
  label:
    fontFamily: "Nunito Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 700
    lineHeight: 1.4
  resume:
    fontFamily: "Arial, Helvetica, sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.45
rounded:
  paper: "6px"
  inner: "14px"
  option: "16px"
  bubble: "18px"
  card: "22px"
  pill: "999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "16px"
  lg: "24px"
  card: "28px"
  gutter: "40px"
components:
  button-next:
    backgroundColor: "{colors.action}"
    textColor: "{colors.action-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.pill}"
    padding: "0 24px"
    height: "44px"
  button-secondary:
    backgroundColor: "{colors.card}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "0 20px"
    height: "44px"
  button-secondary-hover:
    backgroundColor: "{colors.soft}"
  button-disabled:
    backgroundColor: "{colors.soft}"
    textColor: "{colors.ink-3}"
    rounded: "{rounded.pill}"
    height: "44px"
  card:
    backgroundColor: "{colors.card}"
    rounded: "{rounded.card}"
    padding: "28px"
  inset-panel:
    backgroundColor: "{colors.ground}"
    textColor: "{colors.ink-inset}"
    rounded: "{rounded.inner}"
    padding: "16px 18px"
  nav-pill:
    textColor: "{colors.ink-2}"
    rounded: "{rounded.pill}"
    padding: "8px 16px"
  nav-pill-active:
    backgroundColor: "{colors.card}"
    textColor: "{colors.ink}"
  segmented-selected:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.card}"
    rounded: "11px"
    padding: "10px 0"
  chip:
    backgroundColor: "{colors.soft}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    padding: "5px 12px"
  chip-missing:
    textColor: "{colors.ink-2}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    padding: "5px 12px"
  badge-good:
    backgroundColor: "{colors.good-soft}"
    textColor: "{colors.good}"
    rounded: "{rounded.pill}"
    padding: "4px 10px"
  badge-long-shot:
    backgroundColor: "{colors.warn-soft}"
    textColor: "{colors.warn}"
    rounded: "{rounded.pill}"
    padding: "4px 10px"
  input-pill:
    backgroundColor: "{colors.card}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "0 14px"
    height: "44px"
  toast:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.card}"
    rounded: "{rounded.bubble}"
    padding: "12px 18px 12px 12px"
  resume-sheet:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.paper-ink}"
    typography: "{typography.resume}"
    rounded: "{rounded.paper}"
    padding: "40px 48px 44px"
---

# Design System: Jobbi

## Overview

**Creative North Star: "The Warm Kitchen Table"**

Jobbi is the friend who sits with you at the kitchen table in the evening and helps you get one application out the door. The room is warm (a peach ground), everything you need sits on soft white cards, one idea per card, and the voice is plain and kind. Nothing shouts except the one thing you should do next: a single saturated orange pill that always names its action ("Download PDF", "Next", "Try a different job").

The system is a warm consumer app surface, not a dashboard. Fit and keyword facts are said in sentences ("You meet 6 of 7 required", "The ATS will find 14 of 18 keywords") rather than dials and metric tiles. Density is relaxed: generous card padding, 24px gaps, 15px body text. Selection is quiet and made in ink; colour is reserved for action and for status (good, warn, bad), each with its own soft tint.

Two materials coexist and never mix. The app world (peach, white cards, Nunito Sans, mascot) is themeable by season. The resume sheet is a plain document (white, near-black Arial, ruled uppercase headings) that is never themed, because what the user downloads must read cleanly to an ATS.

**Key Characteristics:**
- Warm peach ground, white 22px-radius cards with a soft brown-tinted ambient shadow.
- Exactly one orange next-step button per view, with dark ink text on it.
- Selected states (segmented control, chosen option, active filter, phone tab) use solid ink, never orange.
- Rounded humanist sans (Nunito Sans) at 800 weight for every heading; plain sentences for every label.
- An original chibi mascot that appears only at big moments.
- Seasonal themes swap the ground tint family, the action colour (with its ink and hover) and the mascot folder; nothing else.
- The resume sheet is an untouched ATS-safe document inside the warm app.

## Colors

A warm, low-chroma brown-and-peach neutral family carrying one saturated orange and three quiet status hues.

### Primary
- **Next-Step Orange** (action): the only fill for pressable next steps (`.btn.next`). Always carries Tea-Brown Ink text (action-ink), which clears 5:1 contrast where white would fail at about 3:1. Its hover is the same orange mixed 14% toward white (`color-mix(in oklab, var(--action) 86%, #fff)`), and it casts a soft orange glow (see Elevation). Tints of it (22% for text selection, 55% for the focus ring) are the only other places it appears.

### Neutral
- **Peach Ground** (ground): the page background, and the fill of inset panels inside cards (job description, quoted resume line, weakest-spot note).
- **Card White** (card): every card, secondary button, input and active nav pill.
- **Warm Mist** (soft): the quiet fill for secondary-button hover, chips, the segmented-control track, the resume stage behind the sheet, and disabled buttons.
- **Biscuit Line** (line): hairlines, card dividers, secondary-button and input borders, empty progress segments.
- **Tea-Brown Ink** (ink): primary text, and the solid fill of every selected state and the toast.
- **Cocoa Secondary** (ink-2): hints, metadata, inactive nav and tabs, unselected segment labels.
- **Faded Cocoa** (ink-3): placeholders and disabled-button text only.
- **Inset Brown** (ink-inset): body text inside inset panels on the peach ground.
- **Dashed Biscuit** (miss-dash): the dashed outline of a missing-keyword chip and the underline of an unmatched keyword in the job description.

### Status
- **Fern Green** on **Mint Wash** (good, good-soft): good match badges, met requirements, matched keyword highlights (good mixed 14% with white), completed thinking steps, the healthy key dot.
- **Amber Caution** on **Cream Wash** (warn, warn-soft): long-shot badges and partly met requirements.
- **Brick Red** on **Blush Wash** (bad, bad-soft): the blocked-line flag, rejected-key state and the blocked line on the sheet.

### Resume sheet (never themed)
- **Paper White** (paper), **Print Black** (paper-ink), **Sheet Edge** (paper-edge): the sheet itself. The preview marks reworded lines with **Reworded Butter** (reworded), explained by a legend under the sheet; the mark belongs to the app preview, not to the downloaded PDF.

### Named Rules
**The One Bright Thing Rule.** Full-strength orange appears only on a pressable next step, and each view has at most one. When the next step changes, the orange moves: on a long-shot verdict, Download PDF drops to a secondary button and "Try a different job" takes the orange.

**The Ink Selects Rule.** Anything the user has chosen (segment, option row, filter, phone tab) is filled or outlined in Tea-Brown Ink with white text. Orange never marks a selection.

**The Ink On Orange Rule.** Text and icons on Next-Step Orange are Tea-Brown Ink, never white. A seasonal theme that swaps in a darker action colour sets its own action-ink (white for the example Songkran and Loy Krathong themes) and must keep 4.5:1.

**The Seasonal Swap Rule.** A seasonal theme overrides only the ground tint family (ground, ground-deep, soft, line), the action colour with its action-ink and action-hover, and the mascot art folder. Ink, card white, status colours, type, shape and the resume sheet stay fixed.

## Typography

**Display Font:** Nunito Sans (with ui-sans-serif, system-ui)
**Resume Font:** Arial (with Helvetica), on the resume sheet only

**Character:** Nunito Sans at heavy weight gives soft, rounded, friendly headings without going childish; at regular weight it stays readable for long job descriptions. Arial on the sheet is deliberately plain: it is what an ATS expects.

### Hierarchy
- **Display** (800, 36px, 1.1, -0.025em): the fit verdict only ("Good match", "Probably skip this one"), balanced wrapping.
- **Headline** (800, 28px, 1.3, -0.015em): page titles and check-up questions (22px on phones), max about 30ch.
- **Title** (800, 21px, 1.25): the job title on the job card; also the wordmark.
- **Card Title** (800, 17px, 1.3): card headings, often a plain sentence ("How hard should Jobbi push?").
- **Body** (400, 15px, 1.55): default text; buttons use body size at 800.
- **Hint** (400, 14px): helper lines in Cocoa Secondary; inset panels at 14px with 1.65 line height.
- **Label** (700, 13px): chips, sub-headings inside cards, metadata. Sentence case, no tracking.
- **Resume** (Arial 13px, 1.45): name 22px bold with 0.03em tracking, section headings 12px bold uppercase with 0.08em tracking and a 1px rule.

### Named Rules
**The Say It Plainly Rule.** Labels and headings are sentences in sentence case. Counts are written into them with tabular numerals ("14 of 18 keywords"), not shown as standalone big numbers.

**The Sheet Speaks Arial Rule.** Only the resume sheet uses Arial and uppercase headings; nothing in the app world borrows them.

## Layout

Cards sit on the peach ground with 24px gaps and 28px internal padding (22px on phones). The top bar is 72px tall (60px on phones) with a 40px side gutter (16px on phones), holding the wordmark, pill navigation and the key-status chip pushed right.

The tailor page is a three-column workspace (340px job column, flexible resume column, 320px check column, max 1560px). Below 1180px the check column drops under as a two-up row; below 820px the columns become three tabs (Job, Resume, Check) in a pill tab bar, and the resume header's next-step button goes full width. The check-up is a 220px sticky mascot guide beside a single question card (max 1040px); on phones the guide becomes a row above the card and the Back/Next bar sticks to the bottom of the card. History is a single list card (max 1120px) whose table rows become two-line grid rows on phones. Interactive targets are at least 44px tall.

## Elevation & Depth

Soft, ambient, warm. Cards lift off the ground with a faint two-layer shadow tinted with ink brown, never grey or black. The only coloured shadow is the glow under the orange next-step button. Inside cards, depth is tonal: peach inset panels and the Warm Mist resume stage recess rather than rise.

### Shadow Vocabulary
- **Card lift** (`box-shadow: 0 1px 2px rgba(43,33,24,.05), 0 10px 28px -6px rgba(43,33,24,.08)`): every card, the active nav pill, the phone tab bar, the check-up speech bubble.
- **Action glow** (`box-shadow: 0 6px 16px -4px color-mix(in oklab, var(--action) 55%, transparent)`): the next-step button only; removed when disabled.
- **Selected segment** (`box-shadow: 0 2px 6px -2px rgba(43,33,24,.35)`): the chosen segment in a segmented control.
- **Toast float** (`box-shadow: 0 12px 32px -8px rgba(43,33,24,.4)`): the download toast.

### Named Rules
**The Warm Shadow Rule.** Shadows are ink-brown at low opacity and blurred. No hard offsets, no grey.

## Shapes

Generously rounded and soft. Cards use 22px corners; inset panels and the segmented track 14px; option rows 16px; the speech bubble and toast 18px. Every button, chip, nav item, tab, filter and text input is a full pill (999px). Icons are 18px stroked line drawings (1.9 stroke, round caps and joins) in currentColor. The only near-square shape is the resume sheet (6px top corners), which reads as paper rather than UI. Missing things are drawn with a dashed Biscuit outline instead of a fill.

## Components

### Buttons
Round, sturdy pills that press in slightly (scale 0.97 on active).
- **Shape:** full pill (999px), 44px minimum height, 800 weight, 15px, 8px gap to an optional 18px icon.
- **Next step:** Next-Step Orange with Tea-Brown Ink text, 24px side padding, action glow. Hover lightens toward white.
- **Secondary:** Card White with a 1.5px Biscuit Line border and ink text, 20px padding; hover fills Warm Mist.
- **Disabled:** Warm Mist fill, Faded Cocoa text, no border or glow, not-allowed cursor. The next-step button is disabled while Jobbi is thinking, a line is blocked or the key is rejected.
- **Text link button:** ink, 800 weight, underlined with a 3px offset ("Paste a different job", "Undo").
- **Icon button:** 40px circle with the secondary treatment (history row actions).
- **Focus:** a 3px ring of orange mixed 55% with white, 2px offset.

### Chips
- **Style:** Warm Mist pill, ink text, 13px at 700, 5px 12px padding (14px with 6px 14px for required keywords).
- **Missing:** transparent with a 1.5px dashed Dashed Biscuit border and Cocoa Secondary text.
- **Status badge:** Mint Wash with Fern Green, or Cream Wash with Amber Caution, 800 weight.

### Cards / Containers
- **Corner Style:** 22px.
- **Background:** Card White on Peach Ground.
- **Shadow Strategy:** Card lift (see Elevation).
- **Border:** none; dividers inside are 1px Biscuit Line.
- **Internal Padding:** 28px (22px phone; 40px 44px for the check-up question card).
- **Inset panel:** Peach Ground fill, 14px corners, Inset Brown text, for quoted or pasted material inside a card.

### Inputs / Fields
- **Style:** Card White, 1.5px Biscuit Line border, ink text, Faded Cocoa placeholder, 44px tall. Single-line inputs in the top flow are pills; the free-text "Other" answer is 12px-cornered.
- **Focus:** the shared orange-tint focus ring.

### Navigation
- **Top bar pills:** Cocoa Secondary text at 700, 8px 16px; hover fills Warm Mist; the current page is a Card White pill with card lift and ink text.
- **Phone tabs:** a Card White pill bar of three equal tabs; the selected tab is solid ink with white text.
- **Key status chip:** Card White pill at the right of the top bar with an 8px status dot (Fern Green saved, Brick Red rejected).

### Segmented Control
Three equal segments on a Warm Mist track (14px corners, 4px inset). Unselected labels are Cocoa Secondary at 800; the selected segment is solid ink with white text and the selected-segment shadow. Used for intensity (Strict / Balanced / Stretch).

### Option Row
A full-width answer row for check-up questions: Card White, 1.5px Biscuit Line border, 16px corners, a 22px round marker. Chosen rows take an ink border and a filled ink marker with a white inner ring; hover warms the border and background slightly.

### Fit Verdict
A card led by the display-size verdict sentence, a count line, and the mascot reacting beside it (happy or worried, popping in on reveal). Below it a Peach Ground inset names the weakest spot or the reason, then a list of requirements with 26px circular status icons (Mint Wash check, Cream Wash dash). On a long shot, the card carries the view's next-step button.

### Resume Sheet
The tailored resume preview sits on a Warm Mist stage inside the widest card: white paper, Print Black Arial, single column, centred name and contact lines, ruled uppercase section headings. Reworded lines carry a Reworded Butter highlight explained by a legend; a blocked line gets a Blush Wash fill with a Brick Red outline and a red flag bar above the sheet asking for the user's OK. The sheet never reads theme tokens.

### Mascot
An original chibi character drawn as one consistent SVG with states idle, thinking, happy and worried, loaded from a per-theme folder (`mascot/<theme>/<state>.svg`). It appears at big moments only: the check-up guide with its speech bubble, the fit verdict, the thinking overlay (gently bobbing), the download toast and empty states. A 34px idle mascot also serves as the wordmark's mark. The current art is a placeholder.

### Thinking Overlay and Toast
While tailoring, a blurred Warm Mist veil covers the resume with the thinking mascot and a step list (done steps in Fern Green, the current step in ink at 800). After download, an ink toast with the happy mascot slides up from the bottom right.

## Do's and Don'ts

### Do:
- **Do** give each view exactly one Next-Step Orange button, and name the action on it.
- **Do** put Tea-Brown Ink text on the orange; set a contrast-safe action-ink whenever a theme changes the action colour.
- **Do** mark selections with solid ink and white text.
- **Do** keep one idea per white card, 22px corners, card lift, 28px padding.
- **Do** write labels and results as plain sentences with tabular numerals.
- **Do** keep the resume sheet white, Arial, single column and untouched by theme tokens.
- **Do** load mascot art through the theme's folder so a season can swap it.

### Don't:
- **Don't** use orange for selection, status, headings, links or decoration.
- **Don't** put white text on Next-Step Orange.
- **Don't** build fit or keyword results as score dials, gauges or metric tiles.
- **Don't** let a seasonal theme change ink, card white, status colours, type, radii or the resume sheet.
- **Don't** show the mascot outside the big moments (check-up, verdict, thinking, download toast, empty states), apart from the wordmark.
- **Don't** use grey or hard-offset shadows; shadows are warm and blurred.
- **Don't** bring tables, icons, colour or images onto the downloaded resume; preview marks (reworded, blocked) stay in the app.
