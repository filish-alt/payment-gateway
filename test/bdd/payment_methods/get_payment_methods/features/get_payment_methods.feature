Feature: Get The List of Payment Methods
  As a  User
  I want to Get The List of Payment Methods
  So that I can chose one to process my payment

  # Scenario to create a new user subscription
  Scenario: Get The List of Payment Methods successfully
    Given there are a list of payment methods:
      | name      | label     | logo      | web_support | bill_support | recurring_support | payout_support | status | require_payment_initiation | require_account |
      | CBE       | CBE       | cbe.logo  | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |
      | ENAT_BANK | ENAT_BANK | enat.logo | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |
      | TELE_BIRR | TELE_BIRR | tele.logo | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |
    When the user sends get payment methods request
    Then the user should get the list of payment methods