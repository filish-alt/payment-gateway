Feature: Handle Telebirr Payment Callback
  As a system,
  I want to accept Telebirr payment confirmation details for a user's wallet deposit
  So that I can verify and update the payment status accordingly

  Background:
    Given a user has initiated a wallet deposit with the following details:
      | amount | return_url                 |
      | 100    | https://example.com/return | 

  @happy
  Scenario: Successfully confirm a top-up payment intent
    When telebirr sends successful payment confirmation
    Then the top-up payment intent status should be succeeded
