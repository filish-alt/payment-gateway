Feature: Decline Bill Share Request
  As a participant in a bill share request
  I want to be able to decline my participation
  So that I can opt out of paying my share

  Background:
    Given I am registered on the system:
      | user_id | first_name | last_name | middle_name | email          | phone_number  | wallet_id           |
      | john    | John       | Doe       | Middle      | john4@test.com | +251911111119 | 1000-john-wallet-id |
      | jane    | Jane       | Smith     | Middle      | jane4@test.com | +251922222229 | 1000-jane-wallet-id |
      | bob     | Bob        | Johnson   | Middle      | bob4@test.com  | +251933333339 | 1000-bob-wallet-id  |
    And merchants are available:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And user "john" is authenticated and has created a payment intent:
      | amount | currency | split_bill |
      | 300.00 | ETB      | NO         |
    And user "john" has created a bill share with the following details:
      | note       | share_type | participants |
      | Team lunch | EQUAL      | jane,bob     |

  Scenario: Successfully decline a bill share request
    Given I am authenticated as user "jane"
    When I decline the bill share request with the following details:
      | reason        |
      | Cannot attend |
    Then the decline should be successful
    And my participant status should be "DECLINED"

  Scenario: Successfully decline bill share request without reason
    Given I am authenticated as user "jane"
    When I decline the bill share request with no reason
    Then the decline should be successful
    And my participant status should be "DECLINED"

  Scenario: Cannot decline after already paying
    Given I am authenticated as user "jane"
    And my participant status has been updated to "PAID"
    When I decline the bill share request with the following details:
      | reason   |
      | Too late |
    Then the request should fail with status code 400
    And I should get error message "cannot decline after payment"

  Scenario: Cannot decline if already declined
    Given I am authenticated as user "jane"
    And my participant status has been updated to "DECLINED"
    When I decline the bill share request with the following details:
      | reason         |
      | Double decline |
    Then the request should fail with status code 400
    And I should get error message "participant has already declined"

  Scenario: Cannot decline if bill share is cancelled
    Given I am authenticated as user "jane"
    And the bill share status has been updated to "CANCELED"
    When I decline the bill share request with the following details:
      | reason         |
      | Bill cancelled |
    Then the request should fail with status code 400
    And I should get error message "bill share is no longer active"

  Scenario: Cannot decline if bill share is completed
    Given I am authenticated as user "jane"
    And the bill share status has been updated to "COMPLETED"
    When I decline the bill share request with the following details:
      | reason   |
      | Too late |
    Then the request should fail with status code 400
    And I should get error message "bill share is no longer active"

  Scenario: Cannot decline someone else's bill share request
    Given I am authenticated as user "bob"
    When I decline a bill share request with invalid ID "invalid-uuid"
    Then the request should fail with status code 400
    And I should get error message "invalid share ID"

  Scenario: Cannot decline if not a participant
    Given I am authenticated as user "john"
    When I decline the bill share request with the following details:
      | reason         |
      | I am the payer |
    Then the request should fail with status code 404
    And I should get error message "bill share or participant not found"
