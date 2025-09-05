Feature: Get Bill Share
    As a user
    I want to retrieve a bill share
    So that I can view details of a shared bill

    Background:
        Given I am registered on the system:
            | user_id  | first_name | middle_name | last_name | email             | phone_number | wallet_id                          |
            | user-001 | John       | Doe         | Jr        | john7@example.com | +0234567898  | wallet-001-3e8395e8-c554-45b2-b87c |
            | user-002 | Jane       | Smith       | Sr        | jane7@example.com | +2234567898  | wallet-002-3e8395e8-c554-45b2-b87c |
            | user-003 | Bob        | Johnson     | III       | bob7@example.com  | +3234567898  | wallet-003-3e8395e8-c554-45b2-b87c |
        And merchants are available:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @happy @get-bill-share
    Scenario: Successfully retrieve bill share as payer
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        When I retrieve the bill share
        Then the bill share should be retrieved successfully
        And the bill share should have status "ACTIVE"
        And the bill share should have share type "EQUAL"
        And the bill share payer should be "user-001"
        And the bill share note should be "Lunch expense"

    @error @get-bill-share-participant
    Scenario: Fail to retrieve bill share as non-payer participant
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And I am authenticated as user "user-002"
        When I retrieve the bill share
        Then the request should fail with status code 404
        And I should get error message "bill share not found or access denied"
