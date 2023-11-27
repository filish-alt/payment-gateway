Feature: Send webhook events
    As a system
    I want to notify merchants about events
    So that they can process the event

    # Scenario: Gateway should send successful subscription web hook events successfully
    #     Given there is a successful user subscription event
    #     Then the web hook endpoint should be notified

    # Scenario: Gateway should send failed subscription web hook events successfully
    #     Given there is a successful user subscription event
    #     Then the web hook endpoint should be notified

    # Scenario: Gateway should send successful subscription web hook events to a unresponsive merchant
    #     Given there is a successful user subscription event with invalid call back URL
    #     And the merchant service is down
    #     Then the call back with action "ADD_SUBSCRIPTION_CONFIRMED" status should be "FAILED"

    # Scenario: Gateway should send cancellation web hook events to a responsive merchant
    #     Given there is user subscription with "CANCELED"
    #     When the cancellation web hook event processing starts
    #     Then the web hook endpoint should be notified

    # Scenario: Gateway should send renewal failed web hook events to a responsive merchant
    #     Given there is user subscription with "PASSDUE"
    #     When the cancellation web hook event processing starts
    #     Then the call back with action "FAILED_TO_RENEW_SUBSCRIPTION" status should be "SUCCEEDED"

# this scenario will be implemented when web payment module gets implemented
Scenario: Gateway should send successful one time payment web hook events
    Given there is a successful one time event
    When the web hook event processing starts
    Then the web hook endpoint should be notified