# Generated automations — the HCL equivalent of Automation.kt / Starters.kt / Actions.kt /
# CustomizedAutomations.kt.
#
# Starter and action elements use a single uniform object shape with a `kind` discriminator.
# This is required so Terraform can unify types across all specs (a map value type) and across
# the branches of the action-sequence conditional. The resource's dynamic blocks translate the
# uniform shape back into the typed `starter`/`action` blocks.
#
#   starter element: { kind = "voice"|"schedule", ok_google, schedule_at, schedule_weekdays }
#   action  element: { kind = "on_off"|"delay",   on, devices, delay }

locals {
  room_members  = { for room in local.rooms_ordered : room => [for s in local.shutters_ordered : s if s.room == room] }
  group_members = { for g in local.groups_ordered : g => [for s in local.shutters_ordered : s if contains(s.groups, g)] }

  all_rooms_joined = join(", ", local.rooms_ordered)

  # --- Targets: each carries action, device lists, delay and starters ---

  single_targets = flatten([
    for s in local.shutters_ordered : [
      for a in local.actions : {
        key           = "${local.action_emoji[a]} ${s.device} ${s.room}"
        action        = a
        name          = "${a} ${s.device} ${s.room} roller shutter"
        description   = "Automation to ${local.action_lower[a]} ${s.device} roller shutter for room ${s.room}"
        starters      = [for p in local.action_prefix[a] : { kind = "voice", ok_google = "${p}  la ${s.device} ${local.room_articles[s.room]} ${s.room}", schedule_at = "", schedule_weekdays = [] }]
        raise_devices = ["${s.device} raise - ${s.room}"]
        lower_devices = ["${s.device} lower - ${s.room}"]
        delay_seconds = s.transition
      }
    ]
  ])

  room_targets = flatten([
    for room in local.rooms_ordered : [
      for a in local.actions : {
        key           = "${local.action_emoji[a]} ${room}"
        action        = a
        name          = "${a} ${room} roller shutters"
        description   = "Automation to ${local.action_lower[a]} roller shutters for rooms ${room}"
        starters      = [for p in local.action_prefix[a] : { kind = "voice", ok_google = "${p} le tapparelle ${local.room_articles[room]} ${room}", schedule_at = "", schedule_weekdays = [] }]
        raise_devices = [for s in local.room_members[room] : "${s.device} raise - ${s.room}"]
        lower_devices = [for s in local.room_members[room] : "${s.device} lower - ${s.room}"]
        delay_seconds = max([for s in local.room_members[room] : s.transition]...)
      }
    ]
  ])

  group_targets = flatten([
    for g in local.groups_ordered : [
      for a in local.actions : {
        key           = "${local.action_emoji[a]} ${g}"
        action        = a
        name          = "${a} ${g} roller shutters"
        description   = "Automation to ${local.action_lower[a]} roller shutters for group ${g}"
        starters      = [for p in local.action_prefix[a] : { kind = "voice", ok_google = "${p} le tapparelle del gruppo ${g}", schedule_at = "", schedule_weekdays = [] }]
        raise_devices = [for s in local.group_members[g] : "${s.device} raise - ${s.room}"]
        lower_devices = [for s in local.group_members[g] : "${s.device} lower - ${s.room}"]
        delay_seconds = max([for s in local.group_members[g] : s.transition]...)
      }
    ]
  ])

  all_targets = [
    for a in local.actions : {
      key           = "${local.action_emoji[a]} all"
      action        = a
      name          = "${a} ${local.all_rooms_joined} roller shutters"
      description   = "Automation to ${local.action_lower[a]} roller shutters for rooms ${local.all_rooms_joined}"
      starters      = flatten([for p in local.action_prefix[a] : [for phrase in ["tutte le tapparelle della casa", "tutte le tapparelle"] : { kind = "voice", ok_google = "${p} ${phrase}", schedule_at = "", schedule_weekdays = [] }]])
      raise_devices = [for s in local.shutters_ordered : "${s.device} raise - ${s.room}"]
      lower_devices = [for s in local.shutters_ordered : "${s.device} lower - ${s.room}"]
      delay_seconds = max([for s in local.shutters_ordered : s.transition]...)
    }
  ]

  # "Stop all @22.30" — scheduled neutral position. Weekday order mirrors the Kotlin enum
  # (Sunday before Saturday).
  stop_all_target = {
    key           = "😐✋ stop all @22.30"
    action        = "Stop"
    name          = "Stop all @22.30"
    description   = "Posizione neutra switches at 22.30"
    starters      = [{ kind = "schedule", ok_google = "", schedule_at = "22:30", schedule_weekdays = ["MON", "TUE", "WED", "THU", "FRI", "SUN", "SAT"] }]
    raise_devices = [for s in local.shutters_ordered : "${s.device} raise - ${s.room}"]
    lower_devices = [for s in local.shutters_ordered : "${s.device} lower - ${s.room}"]
    delay_seconds = 0
  }

  # "Alza un po'" / "Abbassa un po'" — nudge all shutters by 20% of travel.
  un_po_all_targets = [
    {
      key           = "🔼🤏 alza un po'"
      action        = "Raise"
      name          = "Alza un po'"
      description   = "Alza le tapparelle un po'"
      starters      = [{ kind = "voice", ok_google = "alza un po' le tapparelle", schedule_at = "", schedule_weekdays = [] }]
      raise_devices = [for s in local.shutters_ordered : "${s.device} raise - ${s.room}"]
      lower_devices = [for s in local.shutters_ordered : "${s.device} lower - ${s.room}"]
      delay_seconds = floor(max([for s in local.shutters_ordered : s.transition]...) * 0.2)
    },
    {
      key           = "🔽🤏 abbassa un po'"
      action        = "Lower"
      name          = "Abbassa un po'"
      description   = "Abbassa le tapparelle un po'"
      starters      = [{ kind = "voice", ok_google = "abbassa un po' le tapparelle", schedule_at = "", schedule_weekdays = [] }]
      raise_devices = [for s in local.shutters_ordered : "${s.device} raise - ${s.room}"]
      lower_devices = [for s in local.shutters_ordered : "${s.device} lower - ${s.room}"]
      delay_seconds = floor(max([for s in local.shutters_ordered : s.transition]...) * 0.2)
    },
  ]

  # Per-shutter "un po'" nudges by 20% of that shutter's travel.
  # NOTE: the original Kotlin had a copy-paste bug where "alza un po' <shutter>" used the Lower
  # action (so it lowered instead of raising). Fixed here — the 🔼🤏 set now uses "Raise".
  un_po_each_targets = flatten([
    for s in local.shutters_ordered : [
      {
        key           = "🔼🤏 alza un po' ${s.device} ${s.room}"
        action        = "Raise"
        name          = "Alza un po' ${s.device} ${s.room}"
        description   = "Alza un po' ${s.device} ${s.room}"
        starters      = [{ kind = "voice", ok_google = "alza un po' la ${s.device} ${local.room_articles[s.room]} ${s.room}", schedule_at = "", schedule_weekdays = [] }]
        raise_devices = ["${s.device} raise - ${s.room}"]
        lower_devices = ["${s.device} lower - ${s.room}"]
        delay_seconds = floor(s.transition * 0.2)
      },
      {
        key           = "🔽🤏 abbassa un po' ${s.device} ${s.room}"
        action        = "Lower"
        name          = "Abbassa un po' ${s.device} ${s.room}"
        description   = "Abbassa un po' ${s.device} ${s.room}"
        starters      = [{ kind = "voice", ok_google = "abbassa un po' la ${s.device} ${local.room_articles[s.room]} ${s.room}", schedule_at = "", schedule_weekdays = [] }]
        raise_devices = ["${s.device} raise - ${s.room}"]
        lower_devices = ["${s.device} lower - ${s.room}"]
        delay_seconds = floor(s.transition * 0.2)
      },
    ]
  ])

  templated_targets = concat(
    local.single_targets,
    local.room_targets,
    local.group_targets,
    local.all_targets,
    [local.stop_all_target],
    local.un_po_all_targets,
    local.un_po_each_targets,
  )

  templated_specs = { for t in local.templated_targets : t.key => {
    name        = t.name
    description = t.description
    enabled     = true
    starters    = t.starters
    actions = (
      t.action == "Stop" ? tolist([
        { kind = "on_off", on = false, devices = concat(t.raise_devices, t.lower_devices), delay = "" },
        ]) : t.action == "Raise" ? tolist([
        { kind = "on_off", on = false, devices = t.lower_devices, delay = "" },
        { kind = "on_off", on = true, devices = t.raise_devices, delay = "" },
        { kind = "delay", on = false, devices = [], delay = "${t.delay_seconds}s" },
        { kind = "on_off", on = false, devices = t.raise_devices, delay = "" },
        ]) : tolist([
        { kind = "on_off", on = false, devices = t.raise_devices, delay = "" },
        { kind = "on_off", on = true, devices = t.lower_devices, delay = "" },
        { kind = "delay", on = false, devices = [], delay = "${t.delay_seconds}s" },
        { kind = "on_off", on = false, devices = t.lower_devices, delay = "" },
      ])
    )
  } }

  # "Colazione estiva" — bespoke two-phase scene: raise the big kitchen shutter 40%, then
  # raise four others fully. Built directly because it concatenates two sequences.
  colazione_big = { device = "tapparella grande", room = "cucina" }
  # Explicit order (piccola cucina, ufficio, bagno nuovo, bagno vecchio) to match the original.
  colazione_rest = [
    { device = "tapparella piccola", room = "cucina", transition = 25 },
    { device = "tapparella", room = "ufficio", transition = 37 },
    { device = "tapparella", room = "bagno nuovo", transition = 25 },
    { device = "tapparella", room = "bagno vecchio", transition = 15 },
  ]
  colazione_specs = {
    "☕️☀️ colazione estiva" = {
      name        = "Colazione estiva"
      description = "Alza le tapparelle per una colazione estiva"
      enabled     = true
      starters    = [{ kind = "voice", ok_google = "colazione estiva", schedule_at = "", schedule_weekdays = [] }]
      actions = tolist([
        { kind = "on_off", on = false, devices = ["${local.colazione_big.device} lower - ${local.colazione_big.room}"], delay = "" },
        { kind = "on_off", on = true, devices = ["${local.colazione_big.device} raise - ${local.colazione_big.room}"], delay = "" },
        { kind = "delay", on = false, devices = [], delay = "${floor(37 * 0.4)}s" },
        { kind = "on_off", on = false, devices = ["${local.colazione_big.device} raise - ${local.colazione_big.room}"], delay = "" },
        { kind = "on_off", on = false, devices = [for s in local.colazione_rest : "${s.device} lower - ${s.room}"], delay = "" },
        { kind = "on_off", on = true, devices = [for s in local.colazione_rest : "${s.device} raise - ${s.room}"], delay = "" },
        { kind = "delay", on = false, devices = [], delay = "${max([for s in local.colazione_rest : s.transition]...)}s" },
        { kind = "on_off", on = false, devices = [for s in local.colazione_rest : "${s.device} raise - ${s.room}"], delay = "" },
      ])
    }
  }

  specs = merge(local.templated_specs, local.colazione_specs)
}

resource "googlehome_automation" "this" {
  for_each = local.specs

  name        = each.value.name
  description = each.value.description
  enabled     = each.value.enabled

  dynamic "starter" {
    for_each = each.value.starters
    content {
      ok_google = starter.value.kind == "voice" ? starter.value.ok_google : null
      schedule  = starter.value.kind == "schedule" ? { at = starter.value.schedule_at, weekdays = starter.value.schedule_weekdays } : null
    }
  }

  dynamic "action" {
    for_each = each.value.actions
    content {
      delay  = action.value.kind == "delay" ? action.value.delay : null
      on_off = action.value.kind == "on_off" ? { on = action.value.on, devices = action.value.devices } : null
    }
  }
}
