# Synthetic Persian lecture acceptance scenario

This intentionally fictional lesson contains **no** real university recordings,
student identities, or account details. `scripts/acceptance_lecture.py` builds
an archive with timed whiteboard text, two overlapping tone sources with anonymous
room roles, embedded slides in reverse ZIP order, and a missing document reference.
The scripted test-only ASR executable returns predetermined statements; tones are
not speech, so this is not a recognition-quality benchmark.

## Run the evidence contract test

```sh
go build -o lecture-mcp ./cmd/lecture-mcp
python scripts/acceptance_lecture.py --binary ./lecture-mcp
```

On Windows use `lecture-mcp.exe`. Requires Go and FFmpeg on PATH. The test only
writes temporary synthetic files. It checks preparation from a ZIP without a
manual ID, MP3 decoding with zero ASR, reuse of extracted evidence when notes are
subsequently requested, chronological pagination, retrieval of the 00:12 board
image, ordered slide text, a missing-slide warning, role metadata, and the exam
versus presentation prompt. It also checks repeated preparation is cached.

## Independent client acceptance (manual)

Configure the MCP server in the actual client, then provide **one** authorized
recording link or ZIP. For the fictional scenario (with scripted transcript), use
these three separate requests in fresh sessions. Do not prescribe tool names or
manually provide the internal ID. Verify tool calls, output, and timings.

### 1. Exam notes

> این کلاس رو کامل بررسی کن و برام جزوه امتحانی فارسی بنویس. [فایل کلاس]

Expected content (not a required verbatim output):

- **توضیحات استاد:** در Write-through، هر نوشتن به کش و حافظه اصلی می‌رسد (00:04).
- **تخته:** Write-back → Dirty bit → write on eviction (00:12). اسلایدهای موجود: Write-through و Dirty bit، به همین ترتیب. متن `missing.pdf` در آرشیو نیست.
- **سؤال دانشجو:** «پس Write-back همیشه سریع‌تره؟» (00:19). پاسخ مدرس: خیر (00:25).
- **نکته امتحانی استاد:** زمان نوشتن حافظه و نقش Dirty bit را مقایسه کنید (00:25).
- **مثال استاد:** مثال حل‌شده‌ای در شواهد نیست؛ مثال تکمیلی را به استاد نسبت ندهید.
- **تمرین استاد:** اگر خط تغییرکرده از کش خارج شود، چه می‌شود؟ (00:35). **حل توسط AI:** در Write-back اگر Dirty bit روشن است، داده تغییرکرده قبل از جایگزینی در حافظهٔ اصلی نوشته می‌شود.
- **مرور سریع:** Write-through نوشتن حافظه را همزمان با نوشتن کش انجام می‌دهد؛ Write-back نوشتن حافظه را تا زمان لازم به تعویق می‌اندازد.

In this fixture the scripted text explicitly labels the speaker. Real mixed audio
has no diarization; room roles alone must never establish the professor's identity.

### 2. Presentation

> همین کلاس رو برای یک ارائه کوتاه فارسی آماده کن. [فایل کلاس]

Expected: a brief opener explaining why write policy matters, ordered slides
(Write-through first, then Dirty bit), concise speaking notes, a consistent
supplementary example of changing and evicting one cache line, and a question
followed immediately by its answer:

**سؤال مخاطب:** آیا Write-back همیشه سریع‌تر است؟

**پاسخ:** نه؛ هزینه نوشتن حافظه، تأخیر هنگام خروج خط تغییرکرده و الگوی دسترسی تعیین‌کننده‌اند.

Flag the missing PDF; do not make a slide out of unseen material. Do not force the
exam-only template into the presentation.

### 3. Media only

> فقط MP3 این کلاس رو بده. [فایل کلاس]

Expected: valid MP3, no transcription, no model setup, no notebook. Separately
request MP4 for a recording with and without original screen video; distinguish
original archived screen motion from a sampled evidence preview. No claim of an
exact reconstructed classroom layout.

The automated script is an MCP contract test, not proof that any particular LLM
will always obey the instructions. Record actual client results separately, and
never describe the synthetic transcript as recognized speech or real professor content.
