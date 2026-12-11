# Reliability test matrix

| Scenario | Method | Expected evidence |
| --- | --- | --- |
| Write failure during backup | Wrap the backend of an isolated local repository and reject restic pack writes | The backup reports an error without a snapshot ID. SHA-256 manifests confirm the source tree is unchanged and the earlier snapshot restores byte for byte. Restic check succeeds afterward. |
| Unfinished operation at restart | Load a history containing a running record | The operation becomes interrupted and the scheduler does not repeat its recorded slot. |
| History written before settings | Inject a schedule-write error after a confirmed backup | The result remains in history and the slot can be reconciled without a second run. |
| Final history replacement fails | Redirect the history destination to a directory after the engine produces a result | The existing checkpoint survives and appears as interrupted after restart. |
| History schema is newer than supported | Load an unsupported version into the history store | Vaultic refuses to overwrite the file. |

These are deterministic tests on synthetic data. Physical removal of a disk,
forced process termination, real disk exhaustion and network faults remain
outside this verified set.
