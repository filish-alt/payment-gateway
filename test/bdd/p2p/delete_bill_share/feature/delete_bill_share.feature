Feature: Delete Bill Share
    As a bill share payer
    I want to delete my bill share
    So that I can cancel shared bills when needed

    Background:
        Given I am registered on the system:
            | user_id  | first_name | middle_name | last_name | email             | phone_number | wallet_id                          |
            | user-001 | John       | Doe         | Jr        | john6@example.com | +6234567896  | wallet-001-3e8395e8-c554-45b2-b87c |
            | user-002 | Jane       | Smith       | Sr        | jane6@example.com | +7234567896  | wallet-002-3e8395e8-c554-45b2-b87c |
            | user-003 | Bob        | Johnson     | III       | bob6@example.com  | +8234567896  | wallet-003-3e8395e8-c554-45b2-b87c |
        And merchants are available:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @happy @delete-bill-share
    Scenario: Successfully delete bill share as payer
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        When I delete the bill share
        Then the bill share should be deleted successfully
        And the returned bill share should have the original data

    @error @non-payer-delete
    Scenario: Fail to delete bill share as non-payer
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And I am authenticated as user "user-002"
        When I delete the bill share
        Then the request should fail with status code 404
        And I should get error message "bill share not found or access denied"
