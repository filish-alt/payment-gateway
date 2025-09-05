Feature: Pay Bill Share
    As a bill share participant
    I want to pay my share of a bill
    So that I can settle my portion of shared expenses

    Background:
        Given I am registered on the system:
            | user_id  | first_name | middle_name | last_name | email             | phone_number | wallet_id                          |
            | user-001 | John       | Doe         | Jr        | 0john@example.com | +5234567890  | wallet-001-3e8395e8-c554-45b2-b87c |
            | user-002 | Jane       | Smith       | Sr        | 0jane@example.com | +5234567891  | wallet-002-3e8395e8-c554-45b2-b87c |
            | user-003 | Bob        | Johnson     | III       | 0bob@example.com  | +5234567892  | wallet-003-3e8395e8-c554-45b2-b87c |
        And merchants are available:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @happy @pay-bill-share
    Scenario: Successfully pay bill share as participant
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And I am authenticated as user "user-002"
        When I pay for the bill share with:
            | note                      |
            | Payment for lunch expense |
        Then the payment should be initiated successfully
        And the payment intent should have status "PENDING"
        And the payment intent should have payment type "P2P"
        And the payment note should be "Payment for lunch expense"

    @happy @pay-bill-share-default-note
    Scenario: Successfully pay bill share with default note
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And I am authenticated as user "user-002"
        When I pay for the bill share with:
            | note |
            |      |
        Then the payment should be initiated successfully
        And the payment note should be "Payment for: Lunch expense"

    @error @already-paid
    Scenario: Fail to pay bill share when already paid
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And participant "user-002" has already paid their share
        And I am authenticated as user "user-002"
        When I pay for the bill share with:
            | note                      |
            | Payment for lunch expense |
        Then the request should fail with status code 400
        And I should get error message "participant has already paid"

    @error @bill-share-completed
    Scenario: Fail to pay bill share when bill is completed
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And the bill share status is updated to "COMPLETED"
        And I am authenticated as user "user-002"
        When I pay for the bill share with:
            | note                      |
            | Payment for lunch expense |
        Then the request should fail with status code 400
        And I should get error message "bill share is no longer active"

    @error @bill-share-cancelled
    Scenario: Fail to pay bill share when bill is cancelled
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And the bill share status is updated to "CANCELED"
        And I am authenticated as user "user-002"
        When I pay for the bill share with:
            | note                      |
            | Payment for lunch expense |
        Then the request should fail with status code 400
        And I should get error message "bill share is no longer active"

    @error @non-participant
    Scenario: Fail to pay bill share as non-participant
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants |
            | Lunch expense | EQUAL      | user-002     |
        And the bill share should be created successfully
        And I am authenticated as user "user-003"
        When I pay for the bill share with:
            | note                      |
            | Payment for lunch expense |
        Then the request should fail with status code 404
        And I should get error message "bill share or participant not found"

