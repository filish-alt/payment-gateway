Feature: Cancel Money Request
  As a user who has created a money request
  I want to be able to cancel the money request
  So that I can withdraw my request for money

  Background:
    Given I am registered on the system:
      | user_id | first_name | last_name | middle_name | email           | phone_number  | wallet_id            |
      | alice   | Alice      | Johnson   | Middle      | alice1@test.com | +251944444441 | 1000-alice-wallet-id |
      | bob     | Bob        | Smith     | Middle      | bob1@test.com   | +251955555551 | 1000-bob-wallet-id   |

  Scenario: Successfully cancel a pending money request
    Given I am authenticated as user "alice"
    And I have created a money request with the following details:
      | from_user_id | amount | note        |
      | bob          | 50.00  | Lunch money |
    When I cancel the money request with the following details:
      | reason           |
      | No longer needed |
    Then the money request should be cancelled successfully
    And the money request should have status "CANCELED"

  Scenario: Successfully cancel money request without reason
    Given I am authenticated as user "alice"
    And I have created a money request with the following details:
      | from_user_id | amount | note         |
      | bob          | 75.00  | Coffee money |
    When I cancel the money request with no reason
    Then the money request should be cancelled successfully
    And the money request should have status "CANCELED"

  Scenario: Cannot cancel money request that is already completed
    Given I am authenticated as user "alice"
    And I have created a money request with the following details:
      | from_user_id | amount | note           |
      | bob          | 100.00 | Shared expense |
    And the money request status has been updated to "SUCCEEDED"
    When I cancel the money request with the following details:
      | reason   |
      | Too late |
    Then the request should fail with status code 400
    And I should get error message "cannot cancel completed money request"

  Scenario: Cannot cancel money request that is already cancelled
    Given I am authenticated as user "alice"
    And I have created a money request with the following details:
      | from_user_id | amount | note      |
      | bob          | 25.00  | Gas money |
    And the money request status has been updated to "CANCELED"
    When I cancel the money request with the following details:
      | reason        |
      | Double cancel |
    Then the request should fail with status code 400
    And I should get error message "money request is already canceled"

  Scenario: Cannot cancel someone else's money request
    Given I am authenticated as user "alice"
    And I have created a money request with the following details:
      | from_user_id | amount | note          |
      | bob          | 30.00  | Movie tickets |
    And I am authenticated as user "bob"
    When I cancel the money request with the following details:
      | reason         |
      | Not my request |
    Then the request should fail with status code 404
    And I should get error message "request not found or access denied"

  Scenario: Cannot cancel with invalid money request ID
    Given I am authenticated as user "alice"
    When I cancel a money request with invalid ID "invalid-uuid"
    Then the request should fail with status code 400
    And I should get error message "invalid request ID"
