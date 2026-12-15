# Table: scalingo_app_event

List events associated to an app.

The `scalingo_app_event` table can be used to query information about an app event, and you must specify which application in the where or join clause using the `app_name` column.

## Examples

### List all events of an application

```sql
select
  created_at,
  type,
  user_username
from
  scalingo_app_event
where
  app_name='caresteouvert-api';
```

### List events of the last hour

Filtering on `created_at` with `>`, `>=` or `=` stops fetching as soon as older events are reached, instead of fetching the whole history.

```sql
select
  created_at,
  type,
  user_username
from
  scalingo_app_event
where
  app_name='caresteouvert-api'
  and created_at > now() - interval '1 hour';
```

### Filter by type edit_variables

```sql
select
  created_at,
  type,
  user_username
from
  scalingo_app_event
where
  app_name='caresteouvert-api'
  and type='edit_variables';
```
