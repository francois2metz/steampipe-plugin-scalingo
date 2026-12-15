# Table: scalingo_user_event

List events associated to your account.

The `scalingo_user_event` table can be used to query information about any events associated to your account.

## Examples

### List all events

```sql
select
  created_at,
  type,
  user_username
from
  scalingo_user_event;
```

### List events of the last 24 hours

Filtering on `created_at` with `>`, `>=` or `=` stops fetching as soon as older events are reached, instead of fetching the whole history.

```sql
select
  created_at,
  type,
  user_username
from
  scalingo_user_event
where
  created_at > now() - interval '24 hours';
```
