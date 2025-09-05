Feature: Cancel Bill Share Request
  As a payer who has created a bill share request
  I want to be able to cancel the bill share request
  So that I can prevent participants from making payments

  Background:
    Given I am registered on the system:
      | user_id | first_name | last_name | middle_name | email          | phone_number  | wallet_id           |
      | john    | John       | Doe       | Middle      | john1@test.com | +251911111110 | 1000-john-wallet-id |
      | jane    | Jane       | Smith     | Middle      | jane1@test.com | +251922222220 | 1000-jane-wallet-id |
      | bob     | Bob        | Johnson   | Middle      | bob1@test.com  | +251933333330 | 1000-bob-wallet-id  |
    And merchants are available:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

  Scenario: Successfully cancel an active bill share request
    Given I am authenticated as user "john"
    And payment intents are created:
      | amount | currency | split_bill |
      | 300.00 | ETB      | NO         |
    And I have created a bill share with the following details:
      | note          | share_type | participants |
      | Dinner at restaurant | EQUAL      | jane,bob     |
    When I cancel the bill share with the following details:
      | reason          |
      | Change of plans |
    Then the bill share should be cancelled successfully
    And the bill share should have status "CANCELED"
    And the bill share note should contain "Change of plans"

  Scenario: Successfully cancel bill share without reason
    Given I am authenticated as user "john"
    And payment intents are created:
      | amount | currency | split_bill |
      | 300.00 | ETB      | NO         |
    And I have created a bill share with the following details:
      | note | share_type | participants |
      | Lunch bill  | EQUAL      | jane         |
    When I cancel the bill share with no reason
    Then the bill share should be cancelled successfully
    And the bill share should have status "CANCELED"

  Scenario: Cannot cancel bill share that is already completed
    Given I am authenticated as user "john"
    And payment intents are created:
      | amount | currency | split_bill |
      | 300.00 | ETB      | NO         |
    And I have created a bill share with the following details:
      | note   | share_type | participants |
      | Movie tickets | EQUAL      | jane         |
    And the bill share status has been updated to "COMPLETED"
    When I cancel the bill share with the following details:
      | reason   |
      | Too late |
    Then the request should fail with status code 400
    And I should get error message "cannot cancel completed bill share"

  Scenario: Cannot cancel bill share that is already cancelled
    Given I am authenticated as user "john"
    And payment intents are created:
      | amount | currency | split_bill |
      | 300.00 | ETB      | NO         |
    And I have created a bill share with the following details:
      | note    | share_type | participants |
      | Coffee expense | EQUAL      | jane         |
    And the bill share status has been updated to "CANCELED"
    When I cancel the bill share with the following details:
      | reason        |
      | Double cancel |
    Then the request should fail with status code 400
    And I should get error message "bill share is already canceled"

