Feature: Get merchant Activity Logs
    As a merchant,
            I want to get an activity logs
                So that I can feach and see my activity
                # Scenario to get the list of active logs
    Scenario: Get The List of activity logs successfully
        Given there are a list of registered activity logs:
            | domain      | action         | url             | ip_address  | user_agent   | browser | os      | device_type | device_model       | app_version | os_version   |
            |-------------|----------------|-----------------|-------------|--------------|---------|---------|-------------|--------------------|-------------|--------------|
            | example.com | LOGIN          | /login          | 192.168.1.1 | Mozilla/5.0  | Chrome  | Windows | Desktop     | Dell XPS           | 1.2.0       | 10.0         |
            | example.com | PURCHASE       | /checkout       | 192.168.1.2 | Safari/14.0  | Safari  | MacOS   | Laptop      | MacBook Pro        | 2.3.1       | 11.2         |
            | example.com | PASSWORD_RESET | /reset-password | 192.168.1.3 | Firefox/92.0 | Firefox | Linux   | Desktop     | ThinkPad           | 3.1.0       | Ubuntu 20.04 |
            | example.com | UPDATE_PROFILE | /profile        | 192.168.1.4 | Edge/97.0    | Edge    | Windows | Tablet      | Surface Pro        | 4.0.2       | 10.0         |
            | example.com | LOGOUT         | /logout         | 192.168.1.5 | Opera/80.0   | Opera   | Android | Mobile      | Samsung Galaxy S21 | 5.2.0       | 12.0         |
            And I am logged in as a merchant user
            And I have the "list-activity-logs" permission
        When the user sends get activitylog list request
        Then the user should get the list of activitylogs