Feature: Handle P2P Payment Callbacks
  As a System
  I want to handle P2P payment callbacks
  So that peer-to-peer transfers are processed correctly

  Background:
    Given users have been registered in the system:
      | sso_id                               | first_name | last_name | phone        | email                | wallet_id                                 | status |
      | 550e8400-e29b-41d4-a716-446655440000 | Alice      | Smith     | 251900123456 | alice.smith@test.com | 1000-550e8400-e29b-41d4-a716-446655440000 | ACTIVE |
      | 660e8400-e29b-41d4-a716-446655440001 | Bob        | Jones     | 251900123457 | bob.jones@test.com   | 1000-660e8400-e29b-41d4-a716-446655440001 | ACTIVE |

  @payment_request
  Scenario: Successfully process payment request callback
    Given there is a payment request payment intent:
      | amount | currency | payment_type | status     | payer_user_id                        | participant_user_id                  | payment_method | note            |
      | 50     | ETB      | P2P          | PROCESSING | 660e8400-e29b-41d4-a716-446655440001 | 550e8400-e29b-41d4-a716-446655440000 | TELEBIRR       | Payment request |
    When the payment provider sends successful P2P callback for payment request
    Then the P2P callback should be processed successfully
    And the payment intent status should be "SUCCEEDED"
    And the participant wallet should be credited with the amount

  @payment_request_failed
  Scenario: Process failed payment request callback
    Given there is a payment request payment intent:
      | amount | currency | payment_type | status     | payer_user_id                        | participant_user_id                  | payment_method | note            |
      | 50     | ETB      | P2P          | PROCESSING | 660e8400-e29b-41d4-a716-446655440001 | 550e8400-e29b-41d4-a716-446655440000 | TELEBIRR       | Payment request |
    When the payment provider sends failed P2P callback for payment request
    Then the P2P callback should be processed for failure
    And the payment intent status should be "FAILED"
    And no wallet should be credited

  @bill_share
  Scenario: Successfully process bill share payment callback
    Given there is a bill share request:
      | amount | note        | share_type | payer_id                             |
      | 100    | Dinner bill | EQUAL      | 550e8400-e29b-41d4-a716-446655440000 |
    And a participant has been added to the bill share:
      | user_id                              | amount |
      | 660e8400-e29b-41d4-a716-446655440001 | 50     |
    And there is a bill share payment intent:
      | amount | currency | payment_type | status     | payer_user_id                        | participant_user_id                  | payment_method |
      | 50     | ETB      | P2P          | PROCESSING | 550e8400-e29b-41d4-a716-446655440000 | 660e8400-e29b-41d4-a716-446655440001 | TELEBIRR       |
    When the payment provider sends successful P2P callback for bill share
    Then the P2P callback should be processed successfully
    And the payment intent status should be "SUCCEEDED"
    And the bill share participant status should be updated to "PAID"
    And the payer wallet should be credited with the amount

  @bill_share_completion
  Scenario: Bill share completion after all participants pay
    Given there is a bill share request with multiple participants:
      | amount | note        | share_type | payer_id                             |
      | 100    | Dinner bill | EQUAL      | 550e8400-e29b-41d4-a716-446655440000 |
    And participants have been added to the bill share:
      | user_id                              | amount | status |
      | 660e8400-e29b-41d4-a716-446655440001 | 50     | PAID   |
    And there is a final bill share payment intent:
      | amount | currency | payment_type | status     | payer_user_id                        | participant_user_id                  | payment_method |
      | 50     | ETB      | P2P          | PROCESSING | 550e8400-e29b-41d4-a716-446655440000 | 660e8400-e29b-41d4-a716-446655440001 | TELEBIRR       |
    When the payment provider sends successful P2P callback for final payment
    Then the P2P callback should be processed successfully
    And the bill share status should be updated to "COMPLETED"
