Feature: Login via SSO
  Scenario: I successfully login with my existing account
    Given My account exists on payment gateway with ssoID <"7f37c7ee-3589-4ec6-8fe4-52fb68da06b3">
    When I try to login with my sso account
    Then I should successfully login with my existing account

  Scenario: I successfully login with my new account
    Given my account does not exist on payment gateway
    When I try to login with my sso account
    Then I should successfully login with a new account