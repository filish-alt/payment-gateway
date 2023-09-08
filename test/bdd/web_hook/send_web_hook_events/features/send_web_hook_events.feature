Feature: Send webhook events
    As a system
    I want to notify merchants about events
    So that they can process the event

    Scenario: Gateway should send successful subscription web hook events successfully
        Given there is a successful user subscription event
        When the web hook event processing starts
        Then the web hook endpoint should be notified

    Scenario: Gateway should send failed subscription web hook events successfully
        Given there is a successful user subscription event
        When the web hook event processing starts
        Then the web hook endpoint should be notified

    # this scenario will be implemented when web payment module gets implemented
    # Scenario: Gateway should send successful one time payment web hook events
    #     Given there is a successful one time event
    #     When the web hook event processing starts
    #     Then the web hook endpoint should be notified

    Scenario: Gateway should send successful subscription web hook events to a unresponsive merchant
        Given there is a successful user subscription event
        And the merchant service is down
        When the web hook event processing starts
        Then the call back status should be failed

    Scenario: Gateway should send cancellation web hook events to a responsive merchant
        Given there is a cancelled user subscription event
        When the cancellation web hook event processing starts
        Then the web hook endpoint should be notified