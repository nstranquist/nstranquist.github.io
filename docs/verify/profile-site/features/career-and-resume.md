# Career history and resume

## Sub-features

- The hero names the role, the location, and an availability line, and links
  the resume PDF, the Experience section, the work, and email.
- The Experience section lists every role, date range, and bullet from the
  nicos-resume career export (`assets/resume/resume.json`), plus education.
- The resume PDF is the phone-free export of the canonical sendable lane. Its
  sha256 must match `resume.json`, or the renderer refuses to build.
- No page and no export carries a phone number. Noise never appears.

## How to get to it (user POV)

1. Open the home page.
2. Select **Resume (PDF)** in the hero, **PDF** in the Experience heading, or
   **Resume (PDF)** in the footer.
3. Select **Experience** in the primary navigation to read the career history.

## Driving it with ndev browser

Preconditions: run `make serve` from the repository root.

1. Open `http://127.0.0.1:8766/`.
2. Confirm that `#experience` is visible and contains `Bayer Crop Science`.
3. Confirm that three links carry `data-arrival-event="resume_pdf"`.
4. Confirm that the hero **Resume (PDF)** button is visible, then request
   `assets/resume/Nicholas_Stranquist_Resume.pdf` (for example with `curl -I`)
   and confirm a `200` `application/pdf` response.

## Refreshing the career data

Run `make public-export` in the private resume repository after any resume release,
then `make verify` here. Never edit `assets/resume/` by hand: the export gates
(one page, fonts, links, bullets, no phone) run only in the resume repository.

## Gotchas

- `identity.name` in `catalog.yaml` must equal the export name. The renderer
  fails when they differ, so the site and the resume can never disagree.
- A `resume_pdf` event proves a click, not a read or a hiring outcome.
