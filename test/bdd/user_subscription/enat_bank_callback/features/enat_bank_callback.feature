Feature: Checkout Subscription with Enat Bank
As a  User
I want to Checkout my subscription with enat bank
So that I can pay for subscription from my enatbank account

Feature: User Subscription with enat bank

  # callback handling success senario
  @Passed
  Scenario: Callback should successfull
    Given the user has pending subscription
    And the user fill the callback confirmation data:
      | subscription_id                      | error_code | conversation_id                      |
      | eaa280c5-5b26-4943-930c-bf7cbcb10002 | 0          | 91680930-f09b-44ef-8057-d7c3bd039d26 |
    When the banks send Callback for processing payment
    Then the callback should successful
    And the payment should be "SUCCEEDED"
    And user subscription should be "ACTIVE"

  # callback handling fail senario
  @Faild
  Scenario: Callback should Failed
    Given the user has pending subscription
    And the user fill the callback confirmation data:
      | subscription_id   | error_code   |
      | <subscription_id> | <error_code> |
    When the banks send Callback for processing payment
    Then the callback should failed
    And the error message should be "<message>"

    Examples:
      | subscription_id                      | error_code | message                |
      | eaa280c5-5b26-4943-930c-bf7cbcb10002 |            | error_code is required |