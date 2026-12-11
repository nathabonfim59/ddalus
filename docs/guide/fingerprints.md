# First fingerprint

Open ddalus from your launcher, or run `ddalus`. The **Fingerprints** page shows a drawing of
both hands. Fingers you have enrolled are highlighted.

![The Fingerprints page](../screenshots/01-fingers.png)

## Enroll a finger

1. Click a finger on the drawing, then **Add this finger**.
2. Touch the sensor when asked. Each accepted touch lights up one more ridge of the mark, and the
   dots under it count the touches your reader needs (nine on most readers).
3. Lift your finger and touch again each time the ridges light up. Shift it slightly between
   touches, so the reader sees more of your print.

![Enrolling, four of nine touches](../screenshots/02-enroll-progress.png)

If a touch is too short, off-centre or not recognised, ddalus says so and asks again. Nothing is
lost: the touches you already made still count.

![A touch that needs to be retried](../screenshots/03-enroll-retry.png)

When the last touch is accepted, the finger is saved by fprintd.

![Enrollment finished](../screenshots/04-enroll-done.png)

::: tip Enroll two fingers
Enroll a finger on each hand, such as both index fingers. You can then unlock with whichever hand
is free.
:::

## Test, re-enroll, delete

Click an enrolled finger for **Test this finger**, **Scan again** (enroll it again) and **Remove**.
**Test sensor** in the sidebar checks against all your fingers at once: touch the reader and
ddalus tells you whether it matched.

![The Test sensor page](../screenshots/05-test.png)

## Next

Enrolled fingers do nothing yet. Choose where they work in
[sudo, lock screens, polkit](./system) and [1Password](./1password).
