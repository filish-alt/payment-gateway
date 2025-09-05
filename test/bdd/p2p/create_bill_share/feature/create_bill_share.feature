Feature: Create Bill Share
    As a user
    I want to create a bill share
    So that I can split expenses with other users

    Background:
        Given I am registered on the system:
            | user_id  | first_name | middle_name | last_name | email              | phone_number | wallet_id                          |
            | user-001 | John       | Doe         | Jr        | john2@example.com  | +5234567893  | wallet-001-3e8395e8-c554-45b2-b87c |
            | user-002 | Jane       | Smith       | Sr        | jane2@example.com  | +3234567893  | wallet-002-3e8395e8-c554-45b2-b87c |
            | user-003 | Bob        | Johnson     | III       | bob2@example.com   | +4234567893  | wallet-003-3e8395e8-c554-45b2-b87c |
            | user-004 | Alice      | Brown       | MD        | alice2@example.com | +1234567892  | wallet-004-3e8395e8-c554-45b2-b87c |
        And merchants are available:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @happy @equal-split
    Scenario: Successfully create bill share with equal split
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | note         |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        When I create a bill share with the following details:
            | note   | share_type | participants      |
            | Lunch expense | EQUAL      | user-002,user-003 |
        Then the bill share should be created successfully
        And the bill share should have status "ACTIVE"
        And the bill share should have share type "EQUAL"
        And each participant should have amount "33.33"
        And the bill share payer should be "user-001"
        And the response should contain a valid bill share ID
        And the bill share note should be "Lunch expense"

    @happy @custom-split
    Scenario: Successfully create bill share with custom split
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | note         |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        When I create a bill share with the following details:
            | note | share_type | participant_amounts           |
            | Dinner bill | CUSTOM     | user-002:30.00,user-003:70.00 |
        Then the bill share should be created successfully
        And the bill share should have status "ACTIVE"
        And the bill share should have share type "CUSTOM"
        And participant "user-002" should have amount "30.00"
        And participant "user-003" should have amount "70.00"

    @happy @single-participant
    Scenario: Successfully create bill share with single participant
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | note         |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        When I create a bill share with the following details:
            | note | share_type | participants |
            | Coffee      | EQUAL      | user-002     |
        Then the bill share should be created successfully
        And the bill share should have status "ACTIVE"
        And the bill share should have share type "EQUAL"
        And participant "user-002" should have amount "50.00"
        And the bill share payer should be "user-001"

    @happy @multiple-participants
    Scenario: Successfully create bill share with multiple participants
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | note         |
            | 500    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        When I create a bill share with the following details:
            | note | share_type | participant_amounts                             |
            | Group event | CUSTOM     | user-002:150.00,user-003:200.00,user-004:150.00 |
        Then the bill share should be created successfully
        And the bill share should have status "ACTIVE"
        And the bill share should have share type "CUSTOM"
        And participant "user-002" should have amount "150.00"
        And participant "user-003" should have amount "200.00"
        And participant "user-004" should have amount "150.00"
        And the bill share payer should be "user-001"

    @error @invalid-custom-amounts
    Scenario: Fail to create bill share with invalid custom amounts
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | note         |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        When I create a bill share with the following details:
            | note     | share_type | participant_amounts           |
            | Invalid amounts | CUSTOM     | user-002:70.00,user-003:50.00 |
        Then the request should fail with status code 400
        And I should get error message "custom amounts cannot exceed total payment intent amount"

    @error @no-participants
    Scenario: Fail to create bill share with no participants
        Given I am authenticated as user "user-001"
        And payment intents are created:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | note         |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent |
        When I create a bill share with the following details:
            | note   | share_type | participants |
            | Lunch expense | EQUAL      |              |
        Then the request should fail with status code 400
        And I should get field error message "participants are required"
