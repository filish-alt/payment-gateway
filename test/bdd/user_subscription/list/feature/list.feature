Feature: Get the List of User Subscriptions
  As a user
  I want to retrieve the list of user subscriptions
  So that I can have the list of plans subscribed by the user



  Background:
    Given there are list of registered user subscriptions:
      | id                                   | price_id                             | last_paid                   | next_payment_expected       | total_cycles_paid | remark                 | processor_initiated | trial_start                 | trial_end                   | current_period_start        | current_period_end          | third_party_id                       | cancel_at_period_end | require_payment_initiation | status |
      | 28c84b35-6b76-4d7e-8b41-aba5760eac6b | fd7dbb9e-4af9-11ee-be56-0242ac120002 | 2023-09-01T12:02:02.898098Z | 2023-10-01T12:02:02.898098Z | 10                | test user subscription | YES                 | 2023-09-01T12:02:02.898098Z | 2023-09-01T12:22:02.898098Z | 2023-09-01T12:02:02.898098Z | 2023-09-01T12:02:02.898098Z | dd4d7390-4afa-11ee-be56-0242ac120002 | YES                  | NO                         | ACTIVE |
      | fd7db432-4af9-11ee-be56-0242ac120002 | fd7dbe5a-4af9-11ee-be56-0242ac120002 | 2023-09-01T12:02:02.898098Z | 2023-10-01T12:02:02.898098Z | 10                | test user subscription | YES                 | 2023-09-01T12:02:02.898098Z | 2023-09-01T12:22:02.898098Z | 2023-09-01T12:02:02.898098Z | 2023-09-01T12:02:02.898098Z | dd4d767e-4afa-11ee-be56-0242ac120002 | YES                  | NO                         | ACTIVE |
      | fd7dba0e-4af9-11ee-be56-0242ac120002 | fd7dbff4-4af9-11ee-be56-0242ac120002 | 2023-09-01T12:02:02.898098Z | 2023-10-01T12:02:02.898098Z | 10                | test user subscription | YES                 | 2023-09-01T12:02:02.898098Z | 2023-09-01T12:22:02.898098Z | 2023-09-01T12:02:02.898098Z | 2023-09-01T12:02:02.898098Z | dd4d7976-4afa-11ee-be56-0242ac120002 | YES                  | YES                        | ACTIVE |

  Scenario: Successfully gets the list of user subscriptions
    When the user send get list of user subscriptions request
    Then the response status code should be 200
    And the system should return User subscriptions list

  Scenario: Successfully gets the list of a customer's subscriptions
    And I am logged in as a customer user
    When the user send get list of customer subscriptions request
    Then the response status code should be 200
