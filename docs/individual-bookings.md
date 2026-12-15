# Individual receptionist bookings

Checked against the [official Russian REST reference](https://developers.yclients.com/ru/) on 2026-12-14. The operation paths below are searchable in that single page. Tests are synthetic, based on reference samples and the supplied record_create_test.go fixture. No live provider calls or credentials were used.

## Migration

Proposed AClinic pin after review and tagging, assuming the tag is available, is github.com/dronm/goyclients v0.10.0. The archive has no tag history. Until then use the reviewed commit. No release is part of this change.

For [JWT authentication](jwt-authentication.md), use a partner JWT for public discovery and an application JWT with branch permissions for private calls. The P and U header examples below describe legacy authentication only.

For legacy clients, keep existing constructors and payment calls. NewYClientsWithBaseURL accepts a trusted HTTPS origin, e.g. https://api.yclients.ru in the current reference. NewYClients keeps the original .com default. Supply a shared *http.Client with a timeout, set User.UserToken before concurrent use and keep HTTPClient and tokens fixed. The configured origin travels with the client wrapper. Custom Do implementations must disable redirects and write retries themselves. Never change package globals while serving requests.

Use NewAvailabilityAPI(company) for online discovery and NewClientAPI / NewRecordAPI for authorized operations. See booking_example_test.go for an exact slot, availability check, confirmed write and separate recovery scan. The examples compile without running writes. New context calls always serialize save_if_busy (default false). Set reminder pointers to zero to disable reminders. Legacy omission rules are unchanged. Context errors now return generic rejection messages to avoid exposing provider text.

## Contract and fixture matrix

All paths start with /api/v1. C is company, S staff, D local YYYY-MM-DD and I the resource ID. P means Bearer partner only. U adds User token with appropriate company permissions. All send JSON and Accept application/vnd.yclients.v2+json. The response column describes data inside the success envelope unless specified. A means repeated service_ids[] parameters, encoded as service_ids%5B%5D. The final column names TestBookingWire subtests.

| Method and path | Auth | Input and limits | Response | Fixture |
| --- | --- | --- | --- | --- |
| GET book_services/C | P | A, staff_id, datetime | services and categories, price_min/max, active, optional staff-specific seance_length | services |
| GET book_staff/C | P | A, datetime | staff array, numeric or quoted ID, bookable | staff |
| GET book_dates/C | P | A, staff_id, date for month or paired date_from/date_to taking precedence | working_dates and booking_dates, monthly maps retained as JSON | dates |
| GET book_times/C/S/D | P | A, S=0 allows any staff | array with time, datetime and duration in seconds, possibly empty | slots, empty |
| POST book_check/C | P | appointments array with correlation id, services as IDs, staff_id, datetime | 201 success with meta, data optional, no reservation | check |
| POST company/C/clients/search | U | ClientFilter JSON, page, page_size up to 200, filters and ordering, ID added to projection | client array and meta.total_count | search |
| GET client/C/I | U | positive ID | one client with matching ID | client |
| POST clients/C | U | explicit name, phone, optional email | 201 client with positive ID | add |
| GET records/C | U | RecordFilter query including page/count, staff, client, creator, date and change windows, include flags, with_deleted=1 or 0 | array, meta, deleted, api_id, last_change_date | list |
| GET record/C/I | U | positive ID | record object | detail |
| POST records/C | U | individual CreateRecord, contact, services, staff, offset datetime, duration, busy policy, reminders | 201 array, require one valid record | create |
| PUT record/C/I | U | UpdateRecord, include flags, sparse move sends datetime and save_if_busy only | 201 object matching I | update, move |
| DELETE record/C/I | U | positive ID | documented 204 without content | cancel |
| POST book_record/C | P | online contact, appointment IDs and numeric service IDs, possible phone verification | array of correlations, record_id and hash | legacy audit only |

The existing create fixture uses 200 and include flags. Both 200 and 201 envelopes are supported for writes. Create forwards existing flags for compatibility, though the reference explicitly lists them on PUT. DELETE also accepts an explicit success envelope on 200/201. Empty 200 and pending 202 remain uncertain. TestBookingFailure covers status, Retry-After, busy rejection, malformed and unconfirmed successes, deadline after dispatch and one call only. TestBookingOrigins exercises parallel origins and cancellation. Existing context and payment tests cover interruption, redirects, size limits and authorization.

## Provider boundaries

- Online eligibility follows online rules and can differ from the staff journal. Working days alone imply no openings. Use the returned slot duration for the entire service combination. A missing duration or price differs from zero. The reference describes ISO timestamps but also shows numeric Unix seconds. Those decode to UTC. Convert to a known company location for local display. The check uses the ISO schema. No documented exclusion of the moving record was found in these online filters. The check ID is only a correlation ID.
- Search returns every match. The individual POST and PUT examples specify client contact fields. Neither operation documents binding an existing client ID plus a distinct visitor. The v2 activity records operation and client_schedules describe client_id and comer_id for other workflows. Do not substitute them for an individual appointment. When a phone is shared, resolve identity in the provider interface before proceeding. Explicit contact creation cannot guarantee who a later phone-based write selects.
- The public AddBookRecord decodes the documented array but its services field sends objects. BookRecordAdd sends numeric IDs but decodes a single object. Both remain unchanged. A decode failure can follow a successful write. Never fall back to another write.
- For moves, fetch by ID, check deleted and last_change_date against the caller's snapshot, then re-read after the sparse PUT. The reference does not promise conditional updates or that every omitted property survives PUT. Verify sparse semantics in a controlled tenant before enabling moves. There is no atomic concurrency guarantee here.
- Inspect IsOutcomeUnknown first, then errors.As for *APIError and errors.Is for context and authorization errors. Read StatusCode and raw RetryAfter on the returned result even on errors. Search and check are read-only POSTs. No automatic write retries. Treat Raw, Meta and returned snapshots as sensitive. Only consume Data after a nil error.
- Reconcile by known record ID or page through a bounded date range including deleted records. Compare api_id, company, staff, time, services and contact. Widen the search if a move or delayed visibility is possible. No documented direct api_id lookup, uniqueness or idempotency guarantee was found. Zero or multiple matches require investigation. A confirmed write means a valid provider response, independent of client attendance or confirmation status.
