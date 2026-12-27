# Minimum scores before a model drives a task (model floor)

An operator can require that a model has scored at least a given value on tool calling and on following
instructions before it may drive an autonomous task. It is off unless a minimum is set.

## How it works

The scores come from the JSON that `nexus-bench score` prints (from nexus-engine), saved to a file.
ARTEX only reads that file. It runs no benchmark and contains no offensive benchmark.

| Setting | Meaning |
|---|---|
| `ARTEX_MIN_TOOL_CALL` | 0 to 1. The lower of the model's `bfcl` and `tau2-bench` values must reach it |
| `ARTEX_MIN_INSTRUCTION` | 0 to 1. The lower of the model's `ifeval` and `ifbench` values must reach it |
| `ARTEX_MODEL_FLOOR_SCORES` | Absolute path of the score report. Required when a minimum is set |
| `ARTEX_MODEL_FLOOR_IMPORTED` | `allow` also counts third-party and vendor figures. By default only runs on the NEXUS network count. Community claims never count |

A model needs at least one counted benchmark of each ability that has a minimum.

The settings and the file are read once, at the first task's model choice. Restart ARTEX after changing them.
With Docker, set the variables on the `server` service and mount the report into it.

```sh
nexus-bench score results/*.json > /etc/artex/model-scores.json
export ARTEX_MODEL_FLOOR_SCORES=/etc/artex/model-scores.json
export ARTEX_MIN_TOOL_CALL=0.7
export ARTEX_MIN_INSTRUCTION=0.6
```

## What is checked

- Every model a task's roles get: the role's bound profile, the task's profile chain and the global model.
- Failover pools leave out members under the floor. A pool is shared, so this also applies to chats that use it.

A refused model makes the task's step fail with an error that starts with `model floor:` and names the model
and the rule. With a chain, the next profile is not tried automatically: choose another model.

## Security

- Once a minimum is set, anything unclear refuses: an unreadable or malformed file, a wrong setting, a model
  that is not in the report, one name that fits two models, or a missing score (CWE-636).
- The file is untrusted input: a plain file of at most 32 MiB, range-checked values (CWE-20, CWE-400, CWE-59).
  Errors never show its content or path (CWE-209).
- The settings come from the server's environment only.

## Limits

- Models are matched by name (the part after the last `/`, ignoring case and punctuation). The check does not
  prove which weights a provider serves. It is a quality guard, not access control.
- The report is not signed. Make it on a computer you trust and keep it writable by you only.
- A score says how the model did on that benchmark. It does not say that a run will be safe. The approval
  and scope controls stay as they are.

## Troubleshooting

| Message | What to do |
|---|---|
| `has no scores in the report` | Add the model's results and export again, or check the profile's model name |
| `has no counted ... score` | The model lacks that benchmark as a network run; run it, or set `ARTEX_MODEL_FLOOR_IMPORTED=allow` |
| `no model may run` | The message names the wrong setting or what is wrong with the file |
