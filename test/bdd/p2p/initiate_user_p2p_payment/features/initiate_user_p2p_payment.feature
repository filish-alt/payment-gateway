Feature: Initiate User P2P Payment
  As a registered user
  I want to send direct payments to other users
  So that I can transfer money peer-to-peer instantly

  Background:
    Given users have been registered in the system:
      | sso_id                               | first_name | last_name | middle_name | phone        | email                  | status |
      | 550e8400-e29b-41d4-a716-446655440005 | John       | Doe       | Michael     | 251990123456 | john99.doe@test.com    | ACTIVE |
      | 660e8400-e29b-41d4-a716-446655440005 | Jane       | Smith     | Marie       | 251990123457 | jane99.smith@test.com  | ACTIVE |
      | 770e8400-e29b-41d4-a716-446655440005 | Bob        | Johnson   | William     | 251990123458 | bob99.johnson@test.com | ACTIVE |
    And system configuration is available
    And ETB currency is available

  @happy_path
  Scenario: Successfully initiate P2P payment with all details
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I initiate a P2P payment with details:
      | recipient_user_id                    | amount | description        | return_url                 |
      | 660e8400-e29b-41d4-a716-446655440005 | 100.50 | Payment for dinner | https://example.com/return |
    Then the P2P payment should be initiated successfully
    And the payment intent should be created with:
      | payment_type | status  | amount | description        | payer_user_id                        | participant_user_id                  |
      | P2P          | PENDING | 100.50 | Payment for dinner | 550e8400-e29b-41d4-a716-446655440005 | 660e8400-e29b-41d4-a716-446655440005 |
    And the payment intent should have a unique reference number
    And the payment intent currency should be ETB

  @happy_path
  Scenario: Successfully initiate P2P payment with minimal details
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I initiate a P2P payment with details:
      | recipient_user_id                    | amount |
      | 660e8400-e29b-41d4-a716-446655440005 | 75.25  |
    Then the P2P payment should be initiated successfully
    And the payment intent should be created with default description "Payment from John to Jane"
    And the payment intent should have ETB currency

  @happy_path
  Scenario: Successfully initiate P2P payment with return URL
    Given I am logged in as user "770e8400-e29b-41d4-a716-446655440005"
    When I initiate a P2P payment with details:
      | recipient_user_id                    | amount | description     | return_url                        |
      | 550e8400-e29b-41d4-a716-446655440005 | 200.00 | Business refund | https://business.com/payment/done |
    Then the P2P payment should be initiated successfully
    And the payment intent should include the return URL "https://business.com/payment/done"

  @validation_errors
  Scenario: Fail to initiate P2P payment with missing recipient
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I attempt to initiate a P2P payment with details:
      | amount | description  |
      | 100.00 | Test payment |
    Then the P2P payment should fail with validation error "recipient user id is required"

  @validation_errors
  Scenario: Fail to initiate P2P payment with invalid amount
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I attempt to initiate a P2P payment with details:
      | recipient_user_id                    | amount | description  |
      | 660e8400-e29b-41d4-a716-446655440005 | 0      | Test payment |
    Then the P2P payment should fail with validation error "amount must be greater than 0"

  @validation_errors
  Scenario: Fail to initiate P2P payment with negative amount
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I attempt to initiate a P2P payment with details:
      | recipient_user_id                    | amount | description  |
      | 660e8400-e29b-41d4-a716-446655440005 | -50.00 | Test payment |
    Then the P2P payment should fail with validation error "amount must be greater than 0"

  @validation_errors
  Scenario: Fail to initiate P2P payment with invalid return URL
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I attempt to initiate a P2P payment with details:
      | recipient_user_id                    | amount | description  | return_url      |
      | 660e8400-e29b-41d4-a716-446655440005 | 100.00 | Test payment | not-a-valid-url |
    Then the P2P payment should fail with validation error "invalid return url provided"

  @business_logic_errors
  Scenario: Fail to initiate P2P payment to self
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I attempt to initiate a P2P payment with details:
      | recipient_user_id                    | amount | description  |
      | 550e8400-e29b-41d4-a716-446655440005 | 100.00 | Self payment |
    Then the P2P payment should fail with error "cannot send money to yourself"

  @business_logic_errors
  Scenario: Fail to initiate P2P payment to non-existent user
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I attempt to initiate a P2P payment with details:
      | recipient_user_id                    | amount | description  |
      | 999e8400-e29b-41d4-a716-446655999999 | 100.00 | Test payment |
    Then the P2P payment should fail with error "user not found"

  @business_logic_errors
  Scenario: Fail to initiate P2P payment to inactive user
    Given there is an inactive user in the system:
      | sso_id                               | first_name | last_name | phone        | email                | status   |
      | 880e8400-e29b-41d4-a716-446655440003 | Alice      | Brown     | 251900123459 | alice.brown@test.com | INACTIVE |
    And I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I attempt to initiate a P2P payment with details:
      | recipient_user_id                    | amount | description  |
      | 880e8400-e29b-41d4-a716-446655440003 | 100.00 | Test payment |
    Then the P2P payment should fail with error "recipient user is not active"

  @edge_cases
  Scenario: Initiate P2P payment with very small amount
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I initiate a P2P payment with details:
      | recipient_user_id                    | amount | description          |
      | 660e8400-e29b-41d4-a716-446655440005 | 0.01   | Minimum valid amount |
    Then the P2P payment should be initiated successfully
    And the payment intent amount should be "0.01"

  @edge_cases
  Scenario: Initiate P2P payment with very large amount
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I initiate a P2P payment with details:
      | recipient_user_id                    | amount    | description          |
      | 660e8400-e29b-41d4-a716-446655440005 | 999999.99 | Maximum valid amount |
    Then the P2P payment should be initiated successfully
    And the payment intent amount should be "999999.99"

  @edge_cases
  Scenario: Initiate P2P payment with long description
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I initiate a P2P payment with details:
      | recipient_user_id                    | amount | description                                                                                           |
      | 660e8400-e29b-41d4-a716-446655440005 | 50.00  | This is a very long description for a P2P payment that tests the system's ability to handle long text |
    Then the P2P payment should be initiated successfully
    And the payment intent description should contain the full text


  @performance
  Scenario: Initiate multiple P2P payments in sequence
    Given I am logged in as user "550e8400-e29b-41d4-a716-446655440005"
    When I initiate P2P payments in sequence:
      | recipient_user_id                    | amount | description |
      | 660e8400-e29b-41d4-a716-446655440005 | 25.00  | Payment 1   |
      | 770e8400-e29b-41d4-a716-446655440005 | 50.00  | Payment 2   |
      | 660e8400-e29b-41d4-a716-446655440005 | 75.00  | Payment 3   |
    Then all P2P payments should be initiated successfully
    And each payment intent should have unique reference numbers
