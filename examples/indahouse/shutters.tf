# Device model — the HCL equivalent of RollerShutter.kt.
#
# Order matters: it determines device order in multi-shutter automations and which
# transition wins as the `delay`. Keep this list in the same order as the Kotlin
# `rollerShutters` list so generated automations match the originals.

locals {
  # Per-room grammatical article used in the Italian voice phrases.
  room_articles = {
    "cucina"        = "della"
    "ufficio"       = "dell'"
    "cameretta"     = "della"
    "camera"        = "della"
    "bagno vecchio" = "del"
    "bagno nuovo"   = "del"
    "lavanderia"    = "della"
  }

  # Ordered list of roller shutters: room, device label, group memberships, transition (sec).
  shutters_ordered = [
    { room = "cucina", device = "tapparella grande", groups = ["mattina", "est"], transition = 37 },
    { room = "cucina", device = "tapparella piccola", groups = ["mattina", "est"], transition = 25 },
    { room = "ufficio", device = "tapparella", groups = ["mattina", "ovest"], transition = 37 },
    { room = "cameretta", device = "tapparella", groups = ["sera", "est", "camere"], transition = 20 },
    { room = "camera", device = "tapparella grande", groups = ["sera", "est", "camere"], transition = 20 },
    { room = "camera", device = "tapparella piccola", groups = ["sera", "est", "camere"], transition = 13 },
    { room = "bagno vecchio", device = "tapparella", groups = ["mattina", "sera", "ovest"], transition = 15 },
    { room = "bagno nuovo", device = "tapparella", groups = ["mattina", "ovest"], transition = 25 },
    { room = "lavanderia", device = "tapparella", groups = ["ovest"], transition = 20 },
  ]

  # Distinct rooms, in first-encounter order (mirrors Kotlin groupBy room order).
  rooms_ordered = distinct([for s in local.shutters_ordered : s.room])

  # Distinct groups, in first-encounter order (mirrors Kotlin groups() order).
  groups_ordered = distinct(flatten([for s in local.shutters_ordered : s.groups]))

  # Action metadata.
  actions      = ["Raise", "Lower", "Stop"]
  action_emoji = { Raise = "🔼", Lower = "🔽", Stop = "✋" }
  action_lower = { Raise = "raise", Lower = "lower", Stop = "stop" }
  action_prefix = {
    Raise = ["alza", "tira su"]
    Lower = ["abbassa", "tira giù"]
    Stop  = ["ferma", "stoppa"]
  }
}
