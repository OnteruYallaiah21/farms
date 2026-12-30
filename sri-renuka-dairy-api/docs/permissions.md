# Permissions

The API supports three roles: `ADMIN`, `OPERATOR`, and `WORKER`.

Authorization is permission-based and deny-by-default. Farm membership is checked on every protected request. Workers are limited to assigned animals and tasks. Users cannot change their own role.

## Live Phase 1 permissions

| Permission | Admin | Operator | Worker |
|---|---|---|---|
| `users.manage` | yes | no | no |
| `users.read` | yes | no | no |
| `farms.manage` | yes | no | no |
| `farms.read` | yes | yes | yes |
| `audit.read` | yes | no | no |
| `milk.create` | no | yes | yes |
| `milk.read` | yes | yes | yes |
| `feed.create` | no | yes | yes |
| `feed.read` | yes | yes | yes |

Users can read their own profile.

## Designed permissions

| Permission | Admin | Operator | Worker |
|---|---|---|---|
| `sheds.read` | yes | yes | assigned |
| `sheds.manage` | yes | no | no |
| `animals.create` | yes | no | no |
| `animals.read` | yes | yes | assigned |
| `animals.update` | yes | no | no |
| `animals.purchase.read` | yes | no | no |
| `animals.purchase.write` | yes | no | no |
| `shifts.manage` | yes | yes | no |
| `tasks.read` | yes | yes | assigned |
| `tasks.update` | yes | yes | assigned |
| `entries.create` | yes | yes | assigned |
| `milk.create` | review | yes | assigned |
| `milk.read` | yes | yes | assigned |
| `milk.verify` | yes | yes | no |
| `observations.create` | review | yes | assigned |
| `feed.create` | review | yes | assigned |
| `water.create` | review | yes | assigned |
| `health.create` | review | yes | assigned |
| `health.release` | yes | yes | no |
| `treatments.create` | yes | yes | no |
| `stock.read` | yes | yes | no |
| `stock.write` | yes | yes | no |
| `expenses.create` | no | yes | no |
| `expenses.submit` | no | yes | no |
| `expenses.approve` | yes | no | no |
| `expenses.reject` | yes | no | no |
| `expenses.return` | yes | no | no |
| `sales.create` | review | yes | no |
| `payments.create` | yes | yes | no |
| `partners.manage` | yes | no | no |
| `corrections.request` | yes | yes | own records |
| `corrections.approve` | yes | no | no |
| `reports.read` | yes | yes | no |
| `financial_reports.read` | yes | no | no |
| `day_close.prepare` | yes | yes | no |
| `settings.manage` | yes | no | no |
| `supply.request` | no | yes | yes |

## Role matrix

| Action | Admin | Operator | Worker |
|---|---|---|---|
| Register or edit animal master | yes | request correction | assigned details only |
| View or change animal purchase price | yes | no | no |
| New calf or animal exit | register or confirm | report event | report observation |
| Daily care, feed, water, and milk | review | enter and verify | assigned readings |
| Routine purchase or expense | decide with comment | create, attach, submit, revise | report need |
| Operating cost data | all bills | own bills | no prices or bills |
| Payment and stock | review and reconcile | record payment and count stock | report quantities |
| Partner accounts and private exports | yes | no | no |
| Close and correction | authorize revisions | prepare close | correct returned tasks |

An Operator who calls an animal write, private price endpoint, or bill decision receives `403`.
