Feature: Wallet Subscription Cancellation
  As a Merchant or Customer
  I want to cancel wallet-based subscriptions
  So that wallet subscriptions are properly cancelled without external provider calls

  Background:
    Given a company has the following wallet subscription plans:
      | name           | description                    | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
      | Immediate Plan | Immediate cancel wallet plan   | 50     | 2025-12-31T23:59:59.000Z   | MONTH     | 1               | YES                      |
      | Period Plan    | Cancel at period end plan      | 100    | 2025-12-31T23:59:59.000Z   | MONTH     | 3               | NO                       |

  Scenario: Cancel wallet subscription immediately via merchant domain
    And a user subscribes to wallet service with third-party_id of "wallet-immediate-001"
    When user requests cancellation via merchant domain
    Then the system processes wallet cancellation successfully
    And the wallet subscription should be cancelled immediately for immediate cancel plans
    And no external callbacks are triggered for wallet cancellation

  Scenario: Cancel wallet subscription immediately via user domain
    And I am logged in as a customer
    And a user subscribes to wallet service with third-party_id of "wallet-immediate-002"
    When user requests cancellation via user domain
    Then the system processes wallet cancellation successfully
    And the wallet subscription should be cancelled immediately for immediate cancel plans
    And no external callbacks are triggered for wallet cancellation

  Scenario: Cancel wallet subscription at period end via merchant domain
    And a user subscribes to wallet service with third-party_id of "wallet-period-001"
    When user requests cancellation via merchant domain
    Then the system processes wallet cancellation successfully
    And the wallet subscription should be cancelled at period end for non-immediate cancel plans
    And no external callbacks are triggered for wallet cancellation

  Scenario: Cancel wallet subscription at period end via user domain
    And I am logged in as a customer
    And a user subscribes to wallet service with third-party_id of "wallet-period-002"
    When user requests cancellation via user domain
    Then the system processes wallet cancellation successfully
    And the wallet subscription should be cancelled at period end for non-immediate cancel plans
    And no external callbacks are triggered for wallet cancellation
