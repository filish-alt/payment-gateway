Feature: List Payment Intents With Details
  As a user
  I want to list my payment intents with comprehensive details
  So that I can view my transaction history with all related information including payment methods, user details, and related entities

  Background:
    Given I am registered on the system:
      | user_id | first_name | middle_name | last_name | email               | phone_number  | wallet_id  |
      | alice   | Alice      | Jane        | Smith     | alice@example.com   | +251911234567 | wallet-001 |
      | bob     | Bob        | John        | Doe       | bob@example.com     | +251911234568 | wallet-002 |
      | charlie | Charlie    | Michael     | Brown     | charlie@example.com | +251911234569 | wallet-003 |
      | diana   | Diana      | Rose        | Johnson   | diana@example.com   | +251911234570 | wallet-004 |
    And merchants are available:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | Test Merchant | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And payment methods are available:
      | name     | label    | logo         | status | web_support |
      | TELEBIRR | Telebirr | telebirr.png | ACTIVE | YES         |
      | MPESA    | M-Pesa   | mpesa.png    | ACTIVE | YES         |
      | CBE      | CBE      | cbe.png      | ACTIVE | YES         |
    And currencies are available:
      | name           | code | status |
      | Ethiopian Birr | ETB  | ACTIVE |

  Scenario: Successfully list all payment intents without filters
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description      | payment_method | payer_user | participant_user | bill_share_note | 
      | ONETIME      | 150.00 | SUCCEEDED | Restaurant bill  | TELEBIRR       | alice      |                  | Dinner split    | 
      | TOPUP        | 200.00 | SUCCEEDED | Wallet top-up    | MPESA          | alice      |                  |                 | 
      | P2P          | 75.00  | SUCCEEDED | Movie tickets    | CBE            | alice      | charlie          | Movie night     | 
      | ONETIME      | 300.00 | PENDING   | Shopping payment | TELEBIRR       | alice      |                  |                 | 
    When I request to list my payment intents with details
    Then the request should succeed with status code 200
    And I should get a list of 4 payment intents with details
    And the payment intents should be ordered by creation date descending
    And the response should contain pagination metadata
    And each payment intent should include comprehensive details

  Scenario: Successfully list payment intents with pagination
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description | payment_method | payer_user | participant_user |
      | ONETIME      | 100.00 | SUCCEEDED | Payment 1   | TELEBIRR       | alice      |                  |
      | ONETIME      | 150.00 | SUCCEEDED | Payment 2   | MPESA          | alice      |                  |
      | TOPUP        | 200.00 | SUCCEEDED | Payment 3   | CBE            | alice      |                  |
      | P2P          | 75.00  | SUCCEEDED | Payment 4   | TELEBIRR       | alice      | bob              |
      | ONETIME      | 300.00 | PENDING   | Payment 5   | MPESA          | alice      |                  |
    When I request to list my payment intents with details with query:
      | page | per_page |
      | 0    | 3        |
    Then the request should succeed with status code 200
    And I should get a list of 3 payment intents with details
    And the response should contain pagination metadata with total 5

  Scenario: Filter payment intents by payment type
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description      | payment_method | payer_user | participant_user |
      | ONETIME      | 150.00 | SUCCEEDED | One-time payment | TELEBIRR       | alice      |                  |
      | TOPUP        | 200.00 | SUCCEEDED | Wallet top-up    | MPESA          | alice      |                  |
      | P2P          | 75.00  | SUCCEEDED | P2P transfer     | CBE            | alice      | bob              |
      | ONETIME      | 100.00 | SUCCEEDED | Another payment  | TELEBIRR       | alice      |                  |
    When I request to list my payment intents with details with query:
      | filter                                                                   |
      | [{"column_field":"payment_type","operator_value":"=","value":"ONETIME"}] |
    Then the request should succeed with status code 200
    And I should get a list of 2 payment intents with details
    And all payment intents should have payment type "ONETIME"

  Scenario: Filter payment intents by status
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description     | payment_method | payer_user |
      | ONETIME      | 150.00 | SUCCEEDED | Successful pay  | TELEBIRR       | alice      |
      | TOPUP        | 200.00 | PENDING   | Pending top-up  | MPESA          | alice      |
      | ONETIME      | 100.00 | SUCCEEDED | Another success | TELEBIRR       | alice      |
    When I request to list my payment intents with details with query:
      | filter                                                               |
      | [{"column_field":"status","operator_value":"=","value":"SUCCEEDED"}] |
    Then the request should succeed with status code 200
    And I should get a list of 2 payment intents with details
    And all payment intents should have status "SUCCEEDED"

  Scenario: Filter payment intents by customer details
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description    | payment_method | payer_user | customer_name |
      | ONETIME      | 150.00 | SUCCEEDED | Customer pay 1 | TELEBIRR       | alice      | John Doe      |
      | ONETIME      | 200.00 | SUCCEEDED | Customer pay 2 | MPESA          | alice      | Jane Smith    |
    When I request to list my payment intents with details with query:
      | filter                                                                        |
      | [{"column_field":"customer_name","operator_value":"contains","value":"John"}] |
    Then the request should succeed with status code 200
    And I should get a list of 0 payment intents with details

  Scenario: Filter payment intents by user details for P2P transactions
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description | payment_method | payer_user | participant_user |
      | P2P          | 150.00 | SUCCEEDED | P2P to Bob  | TELEBIRR       | alice      | bob              |
      | P2P          | 200.00 | SUCCEEDED | P2P to Char | MPESA          | alice      | charlie          |
      | TOPUP        | 100.00 | SUCCEEDED | Just topup  | CBE            | alice      |                  |
    When I request to list my payment intents with details with query:
      | filter                                                                                |
      | [{"column_field":"participant_first_name","operator_value":"contains","value":"bob"}] |
    Then the request should succeed with status code 200
    And I should get a list of 1 payment intents with details

  Scenario: Search payment intents across all searchable fields
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description     | payment_method | payer_user |
      | ONETIME      | 150.00 | SUCCEEDED | Restaurant bill | TELEBIRR       | alice      |
      | TOPUP        | 200.00 | SUCCEEDED | Wallet top-up   | MPESA          | alice      |
    When I request to list my payment intents with details with query:
      | search     |
      | Restaurant |
    Then the request should succeed with status code 200
    And I should get a list of 1 payment intents with details

  Scenario: Complex filtering with multiple conditions
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description | payment_method | payer_user |
      | ONETIME      | 150.00 | SUCCEEDED | Payment 1   | TELEBIRR       | alice      |
      | ONETIME      | 200.00 | PENDING   | Payment 2   | MPESA          | alice      |
      | TOPUP        | 150.00 | SUCCEEDED | Payment 3   | CBE            | alice      |
    When I request to list my payment intents with details with query:
      | filter                                                                                                                                      |
      | [{"column_field":"payment_type","operator_value":"=","value":"ONETIME"},{"column_field":"status","operator_value":"=","value":"SUCCEEDED"}] |
    Then the request should succeed with status code 200
    And I should get a list of 1 payment intents with details
    And all payment intents should have payment type "ONETIME"
    And all payment intents should have status "SUCCEEDED"

  Scenario: List payment intents returns empty result for new user
    Given I am authenticated as user "alice"
    When I request to list my payment intents with details
    Then the request should succeed with status code 200
    And I should get a list of 0 payment intents with details
    And the response should contain pagination metadata

  Scenario: Verify all detailed fields are included in response
    Given I am authenticated as user "alice"
    And I have the following payment intents with details:
      | payment_type | amount | status    | description   | payment_method | payer_user | participant_user | bill_share_note | 
      | P2P          | 150.00 | SUCCEEDED | Complete test | TELEBIRR       | alice      | bob              | Test share      | 
    When I request to list my payment intents with details
    Then the request should succeed with status code 200
    And I should get a list of 1 payment intents with details
    And the payment intent details should include:
      | field            | value    |
      | payment_method   | not_null |
      | payer_user       | not_null |
      | participant_user | not_null |
      | bill_share       | not_null |
      | merchant         | not_null |
