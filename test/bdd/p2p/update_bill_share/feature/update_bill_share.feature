Feature: Update Bill Share
    As a bill share payer
    I want to update my bill share
    So that I can modify the note or status

    Background:
        Given I am registered on the system:
            | user_id  | first_name | middle_name | last_name | email             | phone_number | wallet_id                          |
            | user-001 | John       | Doe         | Jr        | 4john@example.com | +8234567890  | wallet-001-3e8395e8-c554-45b2-b87c |
            | user-002 | Jane       | Smith       | Sr        | 4jane@example.com | +8234567891  | wallet-002-3e8395e8-c554-45b2-b87c |
            | user-003 | Bob        | Johnson     | III       | 4bob@example.com  | +8234567892  | wallet-003-3e8395e8-c554-45b2-b87c |
        And merchants are available:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @happy @update-note
    Scenario: Successfully update bill share note as payer
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        When I update the bill share with:
            | note               |
            | Updated lunch bill |
        Then the bill share should be updated successfully
        And the bill share note should be "Updated lunch bill"
        And the bill share should have status "ACTIVE"

    @happy @update-status
    Scenario: Successfully update bill share status as payer
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        When I update the bill share with:
            | status   |
            | CANCELED |
        Then the bill share should be updated successfully
        And the bill share should have status "CANCELED"

    @happy @update-both
    Scenario: Successfully update bill share note and status as payer
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        When I update the bill share with:
            | note           | status    |
            | Dinner expense | COMPLETED |
        Then the bill share should be updated successfully
        And the bill share note should be "Dinner expense"
        And the bill share should have status "COMPLETED"

    @error @non-payer-update
    Scenario: Fail to update bill share as non-payer
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And I am authenticated as user "user-002"
        When I update the bill share with:
            | note              |
            | Unauthorized edit |
        Then the request should fail with status code 404
        And I should get error message "bill share not found or access denied"

    @error @invalid-status
    Scenario: Fail to update bill share with invalid status
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        When I update the bill share with:
            | status  |
            | INVALID |
        Then the request should fail with status code 400
        And I should get field error message "status must be ACTIVE, COMPLETED, PARTIALLY_PAID, or CANCELED"

