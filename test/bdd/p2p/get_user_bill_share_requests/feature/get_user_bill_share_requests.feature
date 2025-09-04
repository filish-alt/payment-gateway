Feature: Get User Bill Share Requests
    As a user
    I want to retrieve my bill share requests
    So that I can see bills where I am a participant

    Background:
        Given I am registered on the system:
            | user_id  | first_name | middle_name | last_name | email             | phone_number | wallet_id                          |
            | user-001 | John       | Doe         | Jr        | 1john@example.com | +4234567890  | wallet-001-3e8395e8-c554-45b2-b87c |
            | user-002 | Jane       | Smith       | Sr        | 1jane@example.com | +4234567891  | wallet-002-3e8395e8-c554-45b2-b87c |
            | user-003 | Bob        | Johnson     | III       | 1bob@example.com  | +4234567892  | wallet-003-3e8395e8-c554-45b2-b87c |
        And merchants are available:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @happy @get-requests-with-bills
    Scenario: Successfully get bill share requests when user has pending bills
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And I am authenticated as user "user-002"
        When I get my bill share requests
        Then the requests should be retrieved successfully
        And I should have 1 bill share request
        And the first request should have note "Lunch expense"
        And the first request should have status "ACTIVE"
        And the first request should have share type "EQUAL"
        And the first request payer should be "user-001"

    @happy @get-requests-empty
    Scenario: Successfully get empty bill share requests when user has no bills
        Given I am authenticated as user "user-001"
        When I get my bill share requests
        Then the requests should be retrieved successfully
        And I should have 0 bill share requests

    @happy @get-requests-multiple-bills
    Scenario: Successfully get multiple bill share requests
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description           |
            | 150    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent 1 |
        And I create a bill share with the following details:
            | note          | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        And the bill share should be created successfully
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description           |
            | 200    | ETB      | sewasew multi midia | 123124      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent 2 |
        And I create a bill share with the following details:
            | note        | share_type | participants |
            | Dinner bill | EQUAL      | user-002     |
        And the bill share should be created successfully
        And I am authenticated as user "user-002"
        When I get my bill share requests
        Then the requests should be retrieved successfully
        And I should have 2 bill share requests
