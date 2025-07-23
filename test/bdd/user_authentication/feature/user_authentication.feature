Feature: Login via SSO
    Scenario: I successfully login with my existing account
        Given My account exists on payment gateway
        When I try to login with my sso account
        Then I should successfully login with my existing account

    Scenario: I successfully login with my new account
        Given my account does not exist on payment gateway
        When I try to login with my sso account
        Then I should successfully login with a new account