# Capsules

A capsule is a plain-text prompt that you hand to an AI assistant so its answer
comes back in a form vocb can use. Capsules are not data and not a runtime
feature: vocb never runs them, reads them while starting, or sends anything to
an AI. You choose the assistant and provide the capsule together with your own
material.

## Download

**[Download capsules.txt](https://raw.githubusercontent.com/rigid2dvoid/vocb/main/capsules/capsules.txt)**

There is one capsule. It turns notes, lists, or a rough draft you already have
into an import document for vocb. It is a single text file with no setup and
no build step.

## How to use it

1. Download `capsules.txt`, or open it and copy all of its text.
2. Start a conversation with your AI assistant and attach or paste
   `capsules.txt`.
3. Give the assistant the material you already have—notes, a word list, a
   paragraph, or a mix. You can put it in the same message or send it next.
4. Read the answer. Save it as a plain text file, for example
   `vocab-import.txt`. Edit it yourself if anything looks off. If the assistant
   wraps the answer in a Markdown code block, save only the text inside it.
5. Preview the import, then apply it:

   ```sh
   vocb import --dry-run vocab-import.txt
   vocb import vocab-import.txt
   ```

   Use `-` instead of a file name to read from standard input.

6. Open `vocb`. Imported idioms are in Idiom Mode: press `Esc`, then `H` or `L`
   to switch if you are in Vocab Mode.

Nothing is imported by the AI. The AI only produces text; the files and your
database stay under your control.

## What the assistant is told

The capsule asks the assistant to act as a formatter, not an editor:

- Keep the English side exactly as written: spelling, typos, capitalization,
  punctuation, and word order. Do not correct it.
- Use the closest meaning the user intended for the other side. If the wording
  will not fit, choose or minimally rephrase that meaning instead of dropping
  the entry.
- Keep meanings in the language the user used.
- Do not invent, drop, merge, or split items, and keep duplicates.
- Produce only two sections, `[vocab]` and `[idiom]`. Single words and short
  terms go under `[vocab]`; multi-word phrases and idioms go under `[idiom]`.
  If the assistant is unsure, it chooses the closest fit. There is no review
  section.
- Return plain text only, with no explanation or Markdown fences.

An answer looks like this:

```text
[vocab]
serendipity = kebetulan

[idiom]
break the ice = mencairkan suasana
```

AI assistants can still make mistakes or ignore instructions. The capsule asks
for care, but you remain the editor. Keeping your English untouched is the
point: corrections and revisions are yours to make.

## Import format and rules

A file accepted by `vocb import` contains only these parts:

- A `[vocab]` or `[idiom]` section header.
- Entry lines in the form `english = meaning`, with spaces around `=`.
- Blank lines.

Anything else is rejected. The old import file is never modified.

`vocb import` behaves as follows:

- It only adds entries. It never edits or deletes existing data.
- Vocab entries whose English already exists exactly are skipped and reported;
  the old meaning is not overwritten. This also applies to exact repeats
  inside the same file.
- Idiom entries are always added, including duplicates.
- All valid entries are written in one database transaction.
- If any line or section is invalid, the whole file is rejected with line
  numbers and nothing is imported.
- `--dry-run` shows the same summary without leaving any entries behind.

## Privacy

The capsule does not contact anything. When you paste your notes into an AI
assistant, that service receives whatever you send it under its own terms.
vocb itself reads only the text file you pass to `vocb import` and writes to
your local database.
