Feature: User Login to Auth System
    As a registered user in the SSO system
            I want to log in to the auth system
                So that I can access protected resources

    Scenario: I am logged in as a user
        Given A user exists in the SSO system
        When I authenticate with valid user credentials
        Then I should be logged in successfully and should receive a valid authentication token