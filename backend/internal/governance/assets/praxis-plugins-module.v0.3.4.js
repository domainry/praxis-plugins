const icons = {"collapse":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiM1MDYxN2EiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHJlY3Qgd2lkdGg9IjE4IiBoZWlnaHQ9IjE4IiB4PSIzIiB5PSIzIiByeD0iMiIvPjxwYXRoIGQ9Ik0xNSAzdjE4TTggOWwzIDNsLTMgMyIvPjwvZz48L3N2Zz4=","refresh":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiM1MDYxN2EiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHBhdGggZD0iTTMgMTJhOSA5IDAgMCAxIDktOWE5Ljc1IDkuNzUgMCAwIDEgNi43NCAyLjc0TDIxIDgiLz48cGF0aCBkPSJNMjEgM3Y1aC01bTUgNGE5IDkgMCAwIDEtOSA5YTkuNzUgOS43NSAwIDAgMS02Ljc0LTIuNzRMMyAxNiIvPjxwYXRoIGQ9Ik04IDE2SDN2NSIvPjwvZz48L3N2Zz4=","settings":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiM1MDYxN2EiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHBhdGggZD0iTTkuNjcxIDQuMTM2YTIuMzQgMi4zNCAwIDAgMSA0LjY1OSAwYTIuMzQgMi4zNCAwIDAgMCAzLjMxOSAxLjkxNWEyLjM0IDIuMzQgMCAwIDEgMi4zMyA0LjAzM2EyLjM0IDIuMzQgMCAwIDAgMCAzLjgzMWEyLjM0IDIuMzQgMCAwIDEtMi4zMyA0LjAzM2EyLjM0IDIuMzQgMCAwIDAtMy4zMTkgMS45MTVhMi4zNCAyLjM0IDAgMCAxLTQuNjU5IDBhMi4zNCAyLjM0IDAgMCAwLTMuMzItMS45MTVhMi4zNCAyLjM0IDAgMCAxLTIuMzMtNC4wMzNhMi4zNCAyLjM0IDAgMCAwIDAtMy44MzFBMi4zNCAyLjM0IDAgMCAxIDYuMzUgNi4wNTFhMi4zNCAyLjM0IDAgMCAwIDMuMzE5LTEuOTE1Ii8+PGNpcmNsZSBjeD0iMTIiIGN5PSIxMiIgcj0iMyIvPjwvZz48L3N2Zz4=","plus":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiNmZmYiPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiIgZD0iTTUgMTJoMTRtLTctN3YxNCIvPjwvc3ZnPg==","search":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiM1MDYxN2EiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHBhdGggZD0ibTIxIDIxbC00LjM0LTQuMzQiLz48Y2lyY2xlIGN4PSIxMSIgY3k9IjExIiByPSI4Ii8+PC9nPjwvc3ZnPg==","people":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiM1MDYxN2EiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHBhdGggZD0iTTE4IDIxYTggOCAwIDAgMC0xNiAwIi8+PGNpcmNsZSBjeD0iMTAiIGN5PSI4IiByPSI1Ii8+PHBhdGggZD0iTTIyIDIwYzAtMy4zNy0yLTYuNS00LThhNSA1IDAgMCAwLS40NS04LjMiLz48L2c+PC9zdmc+","down":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiM1MDYxN2EiPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiIgZD0ibTYgOWw2IDZsNi02Ii8+PC9zdmc+","next":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiMyNTU0Y2UiPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiIgZD0ibTkgMThsNi02bC02LTYiLz48L3N2Zz4=","mcp":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiMxMjZhNzkiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHBhdGggZD0iTTE3IDE5YTEgMSAwIDAgMS0xLTF2LTJhMiAyIDAgMCAxIDItMmgyYTIgMiAwIDAgMSAyIDJ2MmExIDEgMCAwIDEtMSAxem0wIDJ2LTIiLz48cGF0aCBkPSJNMTkgMTRWNi41YTEgMSAwIDAgMC03IDB2MTFhMSAxIDAgMCAxLTcgMFYxMG0xNiAxMXYtMk0zIDVWMyIvPjxwYXRoIGQ9Ik00IDEwYTIgMiAwIDAgMS0yLTJWNmExIDEgMCAwIDEgMS0xaDRhMSAxIDAgMCAxIDEgMXYyYTIgMiAwIDAgMS0yIDJ6bTMtNVYzIi8+PC9nPjwvc3ZnPg==","skill":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiM3NzUzYmMiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHBhdGggZD0iTTExLjAxNyAyLjgxNGExIDEgMCAwIDEgMS45NjYgMGwxLjA1MSA1LjU1OGEyIDIgMCAwIDAgMS41OTQgMS41OTRsNS41NTggMS4wNTFhMSAxIDAgMCAxIDAgMS45NjZsLTUuNTU4IDEuMDUxYTIgMiAwIDAgMC0xLjU5NCAxLjU5NGwtMS4wNTEgNS41NThhMSAxIDAgMCAxLTEuOTY2IDBsLTEuMDUxLTUuNTU4YTIgMiAwIDAgMC0xLjU5NC0xLjU5NGwtNS41NTgtMS4wNTFhMSAxIDAgMCAxIDAtMS45NjZsNS41NTgtMS4wNTFhMiAyIDAgMCAwIDEuNTk0LTEuNTk0ek0yMCAydjRtMi0yaC00Ii8+PGNpcmNsZSBjeD0iNCIgY3k9IjIwIiByPSIyIi8+PC9nPjwvc3ZnPg==","plugin_bundle":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiMyNTU0Y2UiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHBhdGggZD0iTTEwIDIyVjdhMSAxIDAgMCAwLTEtMUg0YTIgMiAwIDAgMC0yIDJ2MTJhMiAyIDAgMCAwIDIgMmgxMmEyIDIgMCAwIDAgMi0ydi01YTEgMSAwIDAgMC0xLTFIMiIvPjxyZWN0IHdpZHRoPSI4IiBoZWlnaHQ9IjgiIHg9IjE0IiB5PSIyIiByeD0iMSIvPjwvZz48L3N2Zz4=","mcp_enterprise_kb":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiMyNTU0Y2UiPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiIgZD0iTTEyIDd2MTRtLTktM2ExIDEgMCAwIDEtMS0xVjRhMSAxIDAgMCAxIDEtMWg1YTQgNCAwIDAgMSA0IDRhNCA0IDAgMCAxIDQtNGg1YTEgMSAwIDAgMSAxIDF2MTNhMSAxIDAgMCAxLTEgMWgtNmEzIDMgMCAwIDAtMyAzYTMgMyAwIDAgMC0zLTN6Ii8+PC9zdmc+","skill_meeting_summary":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiM3NzUzYmMiPjxnIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiI+PHBhdGggZD0iTTEzLjQgMkg2YTIgMiAwIDAgMC0yIDJ2MTZhMiAyIDAgMCAwIDIgMmgxMmEyIDIgMCAwIDAgMi0ydi03LjRNMiA2aDRtLTQgNGg0bS00IDRoNG0tNCA0aDQiLz48cGF0aCBkPSJNMjEuMzc4IDUuNjI2YTEgMSAwIDEgMC0zLjAwNC0zLjAwNGwtNS4wMSA1LjAxMmEyIDIgMCAwIDAtLjUwNi44NTRsLS44MzcgMi44N2EuNS41IDAgMCAwIC42Mi42MmwyLjg3LS44MzdhMiAyIDAgMCAwIC44NTQtLjUwNnoiLz48L2c+PC9zdmc+","skill_weekly_report":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiMxMjZhNzkiPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiIgZD0iTTEyIDE2djVtNC03djdtNC0xMXYxMW0yLTE4bC04LjY0NiA4LjY0NmEuNS41IDAgMCAxLS43MDggMEw5LjM1NCA4LjM1NGEuNS41IDAgMCAwLS43MDcgMEwyIDE1bTIgM3YzbTQtN3Y3Ii8+PC9zdmc+","dingtalk":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiMxMDg5ZmYiPjxwYXRoIGZpbGw9ImN1cnJlbnRDb2xvciIgZD0iTTEyIDJDNi40NzcgMiAyIDYuNDc3IDIgMTJzNC40NzcgMTAgMTAgMTBzMTAtNC40NzcgMTAtMTBTMTcuNTIzIDIgMTIgMm00LjQ5IDkuMDRsLS4wMDYuMDE0Yy0uNDIuODk4LTEuNTE2IDIuNjYtMS41MTYgMi42NmwtLjAwNS0uMDEybC0uMzIuNTU4aDEuNTQzbC0yLjk0OCAzLjkxOWwuNjctMi42NjZoLTEuMjE1bC40MjItMS43NjNhMTcgMTcgMCAwIDAtMS4yMjMuMzQ5cy0uNjQ2LjM3OC0xLjg2Mi0uNzI5YzAgMC0uODItLjcyMi0uMzQ0LS45MDJjLjIwMi0uMDc3Ljk4MS0uMTc1IDEuNTk1LS4yNTdhODAgODAgMCAwIDEgMS4zMzgtLjE3MnMtMi41NTUuMDM5LTMuMTYxLS4wNTdjLS42MDYtLjA5NS0xLjM3NS0xLjEwNy0xLjUzOS0xLjk5NmMwIDAtLjI1My0uNDg4LjU0NS0uMjU3czQuMTAxLjkgNC4xMDEuOVM4LjI3IDkuMzEyIDcuOTgzIDguOTljLS4yODYtLjMyLS44NDEtMS43NTQtLjc2OS0yLjYzNGMwIDAgLjAzMS0uMjIuMjU3LS4xNmMwIDAgMy4xNzYgMS40NSA1LjM0NyAyLjI0NXM0LjA2IDEuMTk5IDMuODE2IDIuMjI4Yy0uMDIuMDg3LS4wNzIuMjE2LS4xNDQuMzciLz48L3N2Zz4=","wecom":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiMxYTg1ZTYiPjxwYXRoIGZpbGw9ImN1cnJlbnRDb2xvciIgZD0iTTUuNDU4IDE4LjE4NUMzLjM1OSAxNi42NzcgMiAxNC40IDIgMTEuOTA4QzIgNy4zMjMgNi40NzUgMy42IDEyIDMuNnMxMCAzLjcyMyAxMCA4LjMwOGMwIDQuNTg0LTQuNDc1IDguMzA4LTEwIDguMzA4YTExLjQgMTEuNCAwIDAgMS0zLjI3Mi0uNDYyYy0uMDkyLS4wMy0uMjE2LS4wMy0uMzA4LS4wM2MtLjE4NSAwLS4zNy4wNi0uNTI1LjE1M2wtMi4xOTEgMS4yNjJjLS4wNjIuMDMtLjEyNC4wNjEtLjE4Ni4wNjFhLjM0LjM0IDAgMCAxLS4zMzktLjMzOGMwLS4wOTMuMDMtLjE1NC4wNjItLjI0NmMuMDMtLjAzMS4zMDgtMS4wNDcuNDYzLTEuNjYyYzAtLjA2Mi4wMy0uMTU0LjAzLS4yMTVxMC0uMzctLjI3Ny0uNTU0bTMuMjEtNy42NzNjLjcxNyAwIDEuMjg1LS41NjkgMS4yODUtMS4yODZTOS4zODUgNy45NCA4LjY2OCA3Ljk0cy0xLjI4NS41NjgtMS4yODUgMS4yODZjMCAuNzE3LjU2NyAxLjI4NSAxLjI4NSAxLjI4NW02LjY2NiAwYy43MTggMCAxLjI4NS0uNTY5IDEuMjg1LTEuMjg2cy0uNTY3LTEuMjg2LTEuMjg1LTEuMjg2Yy0uNzE3IDAtMS4yODUuNTY4LTEuMjg1IDEuMjg2YzAgLjcxNy41NjggMS4yODUgMS4yODUgMS4yODUiLz48L3N2Zz4=","feishu":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgY29sb3I9IiMwODdlYWQiPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iY3VycmVudENvbG9yIiBzdHJva2UtbGluZWNhcD0icm91bmQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIHN0cm9rZS13aWR0aD0iMiIgZD0iTTE2IDEwYTIgMiAwIDAgMS0yIDJINi44MjhhMiAyIDAgMCAwLTEuNDE0LjU4NmwtMi4yMDIgMi4yMDJBLjcxLjcxIDAgMCAxIDIgMTQuMjg2VjRhMiAyIDAgMCAxIDItMmgxMGEyIDIgMCAwIDEgMiAyem00LTFhMiAyIDAgMCAxIDIgMnYxMC4yODZhLjcxLjcxIDAgMCAxLTEuMjEyLjUwMmwtMi4yMDItMi4yMDJBMiAyIDAgMCAwIDE3LjE3MiAxOUgxMGEyIDIgMCAwIDEtMi0ydi0xIi8+PC9zdmc+","github":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNTYgMjUwIiBjb2xvcj0iIzUwNjE3YSI+PHBhdGggZmlsbD0iIzE2MTYxNCIgZD0iTTEyOC4wMDEgMEM1Ny4zMTcgMCAwIDU3LjMwNyAwIDEyOC4wMDFjMCA1Ni41NTQgMzYuNjc2IDEwNC41MzUgODcuNTM1IDEyMS40NmM2LjM5NyAxLjE4NSA4Ljc0Ni0yLjc3NyA4Ljc0Ni02LjE1OGMwLTMuMDUyLS4xMi0xMy4xMzUtLjE3NC0yMy44M2MtMzUuNjEgNy43NDItNDMuMTI0LTE1LjEwMy00My4xMjQtMTUuMTAzYy01LjgyMy0xNC43OTUtMTQuMjEzLTE4LjczLTE0LjIxMy0xOC43M2MtMTEuNjEzLTcuOTQ0Ljg3Ni03Ljc4Ljg3Ni03Ljc4YzEyLjg1My45MDIgMTkuNjIxIDEzLjE5IDE5LjYyMSAxMy4xOWMxMS40MTcgMTkuNTY4IDI5Ljk0NSAxMy45MTEgMzcuMjQ5IDEwLjY0YzEuMTQ5LTguMjcyIDQuNDY2LTEzLjkyIDguMTI3LTE3LjExNmMtMjguNDMxLTMuMjM2LTU4LjMxOC0xNC4yMTItNTguMzE4LTYzLjI1OGMwLTEzLjk3NSA1LTI1LjM5NCAxMy4xODgtMzQuMzU4Yy0xLjMyOS0zLjIyNC01LjcxLTE2LjI0MiAxLjI0LTMzLjg3NGMwIDAgMTAuNzQ5LTMuNDQgMzUuMjEgMTMuMTIxYzEwLjIxLTIuODM2IDIxLjE2LTQuMjU4IDMyLjAzOC00LjMwN2MxMC44NzguMDQ5IDIxLjgzNyAxLjQ3IDMyLjA2NiA0LjMwN2MyNC40MzEtMTYuNTYgMzUuMTY1LTEzLjEyIDM1LjE2NS0xMy4xMmM2Ljk2NyAxNy42MyAyLjU4NCAzMC42NSAxLjI1NSAzMy44NzNjOC4yMDcgOC45NjQgMTMuMTczIDIwLjM4MyAxMy4xNzMgMzQuMzU4YzAgNDkuMTYzLTI5Ljk0NCA1OS45ODgtNTguNDQ3IDYzLjE1N2M0LjU5MSAzLjk3MiA4LjY4MiAxMS43NjIgOC42ODIgMjMuNzA0YzAgMTcuMTI2LS4xNDggMzAuOTEtLjE0OCAzNS4xMjZjMCAzLjQwNyAyLjMwNCA3LjM5OCA4Ljc5MiA2LjE0QzIxOS4zNyAyMzIuNSAyNTYgMTg0LjUzNyAyNTYgMTI4LjAwMkMyNTYgNTcuMzA3IDE5OC42OTEgMCAxMjguMDAxIDBtLTgwLjA2IDE4Mi4zNGMtLjI4Mi42MzYtMS4yODMuODI3LTIuMTk0LjM5Yy0uOTI5LS40MTctMS40NS0xLjI4NC0xLjE1LTEuOTIyYy4yNzYtLjY1NSAxLjI3OS0uODM4IDIuMjA1LS4zOTljLjkzLjQxOCAxLjQ2IDEuMjkzIDEuMTM5IDEuOTMxbTYuMjk2IDUuNjE4Yy0uNjEuNTY2LTEuODA0LjMwMy0yLjYxNC0uNTkxYy0uODM3LS44OTItLjk5NC0yLjA4Ni0uMzc1LTIuNjZjLjYzLS41NjYgMS43ODctLjMwMSAyLjYyNi41OTFjLjgzOC45MDMgMSAyLjA4OC4zNjMgMi42Nm00LjMyIDcuMTg4Yy0uNzg1LjU0NS0yLjA2Ny4wMzQtMi44Ni0xLjEwNGMtLjc4NC0xLjEzOC0uNzg0LTIuNTAzLjAxNy0zLjA1Yy43OTUtLjU0NyAyLjA1OC0uMDU1IDIuODYxIDEuMDc1Yy43ODIgMS4xNTcuNzgyIDIuNTIyLS4wMTkgMy4wOG03LjMwNCA4LjMyNWMtLjcwMS43NzQtMi4xOTYuNTY2LTMuMjktLjQ5Yy0xLjExOS0xLjAzMi0xLjQzLTIuNDk2LS43MjYtMy4yN2MuNzEtLjc3NiAyLjIxMy0uNTU4IDMuMzE1LjQ5YzEuMTEgMS4wMyAxLjQ1IDIuNTA1LjcwMSAzLjI3bTkuNDQyIDIuODFjLS4zMSAxLjAwMy0xLjc1IDEuNDU5LTMuMTk5IDEuMDMzYy0xLjQ0OC0uNDM5LTIuMzk1LTEuNjEzLTIuMTAzLTIuNjI2Yy4zMDEtMS4wMSAxLjc0Ny0xLjQ4NCAzLjIwNy0xLjAyOGMxLjQ0Ni40MzYgMi4zOTYgMS42MDIgMi4wOTUgMi42MjJtMTAuNzQ0IDEuMTkzYy4wMzYgMS4wNTUtMS4xOTMgMS45My0yLjcxNSAxLjk1Yy0xLjUzLjAzNC0yLjc2OS0uODItMi43ODYtMS44NmMwLTEuMDY1IDEuMjAyLTEuOTMyIDIuNzMzLTEuOTU4YzEuNTIyLS4wMyAyLjc2OC44MTggMi43NjggMS44NjhtMTAuNTU1LS40MDVjLjE4MiAxLjAzLS44NzUgMi4wODgtMi4zODcgMi4zN2MtMS40ODUuMjcxLTIuODYxLS4zNjUtMy4wNS0xLjM4NmMtLjE4NC0xLjA1Ni44OTMtMi4xMTQgMi4zNzYtMi4zODdjMS41MTQtLjI2MyAyLjg2OC4zNTYgMy4wNjEgMS40MDMiLz48L3N2Zz4=","jira":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNTYgMjU2IiBjb2xvcj0iIzUwNjE3YSI+PGRlZnM+PGxpbmVhckdyYWRpZW50IGlkPSJTVkdTQkk3b2JhQyIgeDE9Ijk4LjAzMSUiIHgyPSI1OC44ODglIiB5MT0iLjE2MSUiIHkyPSI0MC43NjYlIj48c3RvcCBvZmZzZXQ9IjE4JSIgc3RvcC1jb2xvcj0iIzAwNTJjYyIvPjxzdG9wIG9mZnNldD0iMTAwJSIgc3RvcC1jb2xvcj0iIzI2ODRmZiIvPjwvbGluZWFyR3JhZGllbnQ+PGxpbmVhckdyYWRpZW50IGlkPSJTVkdIaWZabGJ6RSIgeDE9IjEwMC42NjUlIiB4Mj0iNTUuNDAyJSIgeTE9Ii40NTUlIiB5Mj0iNDQuNzI3JSI+PHN0b3Agb2Zmc2V0PSIxOCUiIHN0b3AtY29sb3I9IiMwMDUyY2MiLz48c3RvcCBvZmZzZXQ9IjEwMCUiIHN0b3AtY29sb3I9IiMyNjg0ZmYiLz48L2xpbmVhckdyYWRpZW50PjwvZGVmcz48cGF0aCBmaWxsPSIjMjY4NGZmIiBkPSJNMjQ0LjY1OCAwSDEyMS43MDdhNTUuNSA1NS41IDAgMCAwIDU1LjUwMiA1NS41MDJoMjIuNjQ5Vjc3LjM3Yy4wMiAzMC42MjUgMjQuODQxIDU1LjQ0NyA1NS40NjYgNTUuNDY3VjEwLjY2NkMyNTUuMzI0IDQuNzc3IDI1MC41NSAwIDI0NC42NTggMCIvPjxwYXRoIGZpbGw9InVybCgjU1ZHU0JJN29iYUMpIiBkPSJNMTgzLjgyMiA2MS4yNjJINjAuODcyYy4wMTkgMzAuNjI1IDI0Ljg0IDU1LjQ0NyA1NS40NjYgNTUuNDY3aDIyLjY0OXYyMS45MzhjLjAzOSAzMC42MjUgMjQuODc3IDU1LjQzIDU1LjUwMiA1NS40M1Y3MS45M2MwLTUuODkxLTQuNzc2LTEwLjY2Ny0xMC42NjctMTAuNjY3Ii8+PHBhdGggZmlsbD0idXJsKCNTVkdIaWZabGJ6RSkiIGQ9Ik0xMjIuOTUxIDEyMi40ODlIMGMwIDMwLjY1MyAyNC44NSA1NS41MDIgNTUuNTAyIDU1LjUwMmgyMi43MnYyMS44NjdjLjAyIDMwLjU5NyAyNC43OTggNTUuNDA4IDU1LjM5NiA1NS40NjZWMTMzLjE1NmMwLTUuODkxLTQuNzc2LTEwLjY2Ny0xMC42NjctMTAuNjY3Ii8+PC9zdmc+","google_drive":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNTYgMjI5IiBjb2xvcj0iIzUwNjE3YSI+PHBhdGggZmlsbD0iIzAwNjZkYSIgZD0ibTE5LjM1NCAxOTYuMDM0bDExLjI5IDE5LjVjMi4zNDYgNC4xMDYgNS43MTggNy4zMzIgOS42NzcgOS42NzhxMTcuMDA5LTIxLjU5MSAyMy42OC0zMy4xMzdxNi43Ny0xMS43MTcgMTYuNjQxLTM2LjY1NXEtMjYuNjA0LTMuNTAyLTQwLjMyLTMuNTAycS0xMy4xNjUgMC00MC4zMjIgMy41MDJjMCA0LjU0NSAxLjE3MyA5LjA5IDMuNTE5IDEzLjE5NnoiLz48cGF0aCBmaWxsPSIjZWE0MzM1IiBkPSJNMjE1LjY4MSAyMjUuMjEyYzMuOTYtMi4zNDYgNy4zMzItNS41NzIgOS42NzctOS42NzdsNC42OTItOC4wNjRsMjIuNDM0LTM4Ljg1NWEyNi41NyAyNi41NyAwIDAgMCAzLjUxOC0xMy4xOTZxLTI3LjMxNS0zLjUwMi00MC4yNDctMy41MDJxLTEzLjg5OSAwLTQwLjI0OCAzLjUwMnE5Ljc1NCAyNS4wNzUgMTYuNDIyIDM2LjY1NXE2LjcyNCAxMS42ODMgMjMuNzUyIDMzLjEzNyIvPjxwYXRoIGZpbGw9IiMwMDgzMmQiIGQ9Ik0xMjguMDAxIDczLjMxMXExOS42OC0yMy43NjggMjcuMTI1LTM2LjY1NXE1Ljk5Ni0xMC4zNzcgMTMuMTk2LTMzLjEzN0MxNjQuMzYzIDEuMTczIDE1OS44MTggMCAxNTUuMTI2IDBoLTU0LjI1Qzk2LjE4NCAwIDkxLjY0IDEuMzIgODcuNjggMy41MTlxOS4xNiAyNi4xMDMgMTUuNTQ0IDM3LjE1NHE3LjA1NiAxMi4yMTMgMjQuNzc3IDMyLjYzOCIvPjxwYXRoIGZpbGw9IiMyNjg0ZmMiIGQ9Ik0xNzUuMzYgMTU1LjQySDgwLjY0MmwtNDAuMzIgNjkuNzkyYzMuOTU4IDIuMzQ2IDguNTAzIDMuNTE5IDEzLjE5NSAzLjUxOWgxNDguOTY4YzQuNjkyIDAgOS4yMzgtMS4zMiAxMy4xOTYtMy41MnoiLz48cGF0aCBmaWxsPSIjMDBhYzQ3IiBkPSJNMTI4LjAwMSA3My4zMTFMODcuNjgxIDMuNTJjLTMuOTYgMi4zNDYtNy4zMzIgNS41NzEtOS42NzggOS42NzdMMy41MTkgMTQyLjIyNEEyNi41NyAyNi41NyAwIDAgMCAwIDE1NS40Mmg4MC42NDJ6Ii8+PHBhdGggZmlsbD0iI2ZmYmEwMCIgZD0ibTIxNS4yNDIgNzcuNzFsLTM3LjI0My02NC41MTRjLTIuMzQ1LTQuMTA2LTUuNzE4LTcuMzMxLTkuNjc3LTkuNjc3bC00MC4zMiA2OS43OTJsNDcuMzU4IDgyLjEwOWg4MC40OTZjMC00LjU0Ni0xLjE3My05LjA5LTMuNTE5LTEzLjE5NnoiLz48L3N2Zz4=","gmail":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNTYgMTkzIiBjb2xvcj0iIzUwNjE3YSI+PHBhdGggZmlsbD0iIzQyODVmNCIgZD0iTTU4LjE4MiAxOTIuMDVWOTMuMTRMMjcuNTA3IDY1LjA3N0wwIDQ5LjUwNHYxMjUuMDkxYzAgOS42NTggNy44MjUgMTcuNDU1IDE3LjQ1NSAxNy40NTV6Ii8+PHBhdGggZmlsbD0iIzM0YTg1MyIgZD0iTTE5Ny44MTggMTkyLjA1aDQwLjcyN2M5LjY1OSAwIDE3LjQ1NS03LjgyNiAxNy40NTUtMTcuNDU1VjQ5LjUwNWwtMzEuMTU2IDE3LjgzN2wtMjcuMDI2IDI1Ljc5OHoiLz48cGF0aCBmaWxsPSIjZWE0MzM1IiBkPSJtNTguMTgyIDkzLjE0bC00LjE3NC0zOC42NDdsNC4xNzQtMzYuOTg5TDEyOCA2OS44NjhsNjkuODE4LTUyLjM2NGw0LjY2OSAzNC45OTJsLTQuNjY5IDQwLjY0NEwxMjggMTQ1LjUwNHoiLz48cGF0aCBmaWxsPSIjZmJiYzA0IiBkPSJNMTk3LjgxOCAxNy41MDRWOTMuMTRMMjU2IDQ5LjUwNFYyNi4yMzFjMC0yMS41ODUtMjQuNjQtMzMuODktNDEuODktMjAuOTQ1eiIvPjxwYXRoIGZpbGw9IiNjNTIyMWYiIGQ9Im0wIDQ5LjUwNGwyNi43NTkgMjAuMDdMNTguMTgyIDkzLjE0VjE3LjUwNEw0MS44OSA1LjI4NkMyNC42MS03LjY2IDAgNC42NDYgMCAyNi4yM3oiLz48L3N2Zz4=","linear":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNTYgMjU2IiBjb2xvcj0iIzUwNjE3YSI+PHBhdGggZmlsbD0iIzIyMjMyNiIgZD0ibTguMTc0IDEwMi42MTNsMTQ1LjIxMyAxNDUuMjEzYzIuMTIgMi4xMiAxLjA5NyA1LjcyLTEuODUgNi4yN2ExMjggMTI4IDAgMCAxLTE1LjAyIDEuODk2YTMuNzggMy43OCAwIDAgMS0yLjkyLTEuMTA5TDEuMTE3IDEyMi40MDNhMy43OCAzLjc4IDAgMCAxLTEuMTA5LTIuOTJjLjM0LTUuMDk1Ljk3OC0xMC4xMDcgMS44OTYtMTUuMDJjLjU1LTIuOTQ3IDQuMTUtMy45NyA2LjI3LTEuODVtLTQuMDkyIDU4Ljc5NmMtLjk3LTMuNjE0IDMuMy01Ljg5NCA1Ljk0Ni0zLjI0OGw4Ny44MSA4Ny44MTFjMi42NDcgMi42NDYuMzY3IDYuOTE1LTMuMjQ3IDUuOTQ2Yy00NC4wMy0xMS44MDUtNzguNzA0LTQ2LjQ3OC05MC41MS05MC41MDltMTIuNzI3LTk3LjI0NWMxLjIzMy0yLjEzNSA0LjE0Ny0yLjQ2MyA1Ljg5LS43MTlMMTkyLjU1NiAyMzMuM2MxLjc0NCAxLjc0NCAxLjQxNyA0LjY1OC0uNzIgNS44OTFhMTI4IDEyOCAwIDAgMS0xMS4xIDUuNzA1Yy0xLjQzLjY1LTMuMTEuMzIyLTQuMjItLjc5TDExLjg5MyA3OS40ODdjLTEuMTExLTEuMTEyLTEuNDM5LTIuNzktLjc5LTQuMjIxYTEyOCAxMjggMCAwIDEgNS43MDYtMTEuMU0xMjcuODYgMEMxOTguNjMgMCAyNTYgNTcuMzcgMjU2IDEyOC4xNGMwIDM3LjU3LTE2LjE2OCA3MS4zNjItNDEuOTI2IDk0LjhjLTEuNDg3IDEuMzU0LTMuNzY4IDEuMjY0LTUuMTktLjE1N0wzMy4yMTcgNDcuMTE2Yy0xLjQyMS0xLjQyMi0xLjUxLTMuNzAzLS4xNTgtNS4xOUM1Ni40OTggMTYuMTY4IDkwLjI5MSAwIDEyNy44NiAwIi8+PC9zdmc+","slack":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNTYgMjU2IiBjb2xvcj0iIzUwNjE3YSI+PHBhdGggZmlsbD0iI2UwMWU1YSIgZD0iTTUzLjg0MSAxNjEuMzJjMCAxNC44MzItMTEuOTg3IDI2LjgyLTI2LjgxOSAyNi44MlMuMjAzIDE3Ni4xNTIuMjAzIDE2MS4zMmMwLTE0LjgzMSAxMS45ODctMjYuODE4IDI2LjgyLTI2LjgxOEg1My44NHptMTMuNDEgMGMwLTE0LjgzMSAxMS45ODctMjYuODE4IDI2LjgxOS0yNi44MThzMjYuODE5IDExLjk4NyAyNi44MTkgMjYuODE5djY3LjA0N2MwIDE0LjgzMi0xMS45ODcgMjYuODItMjYuODIgMjYuODJjLTE0LjgzIDAtMjYuODE4LTExLjk4OC0yNi44MTgtMjYuODJ6Ii8+PHBhdGggZmlsbD0iIzM2YzVmMCIgZD0iTTk0LjA3IDUzLjYzOGMtMTQuODMyIDAtMjYuODItMTEuOTg3LTI2LjgyLTI2LjgxOVM3OS4yMzkgMCA5NC4wNyAwczI2LjgxOSAxMS45ODcgMjYuODE5IDI2LjgxOXYyNi44MnptMCAxMy42MTNjMTQuODMyIDAgMjYuODE5IDExLjk4NyAyNi44MTkgMjYuODE5cy0xMS45ODcgMjYuODE5LTI2LjgyIDI2LjgxOUgyNi44MkMxMS45ODcgMTIwLjg4OSAwIDEwOC45MDIgMCA5NC4wNjljMC0xNC44MyAxMS45ODctMjYuODE4IDI2LjgxOS0yNi44MTh6Ii8+PHBhdGggZmlsbD0iIzJlYjY3ZCIgZD0iTTIwMS41NSA5NC4wN2MwLTE0LjgzMiAxMS45ODctMjYuODIgMjYuODE4LTI2LjgyczI2LjgyIDExLjk4OCAyNi44MiAyNi44MnMtMTEuOTg4IDI2LjgxOS0yNi44MiAyNi44MTlIMjAxLjU1em0tMTMuNDEgMGMwIDE0LjgzMi0xMS45ODggMjYuODE5LTI2LjgyIDI2LjgxOWMtMTQuODMxIDAtMjYuODE4LTExLjk4Ny0yNi44MTgtMjYuODJWMjYuODJDMTM0LjUwMiAxMS45ODcgMTQ2LjQ4OSAwIDE2MS4zMiAwczI2LjgxOSAxMS45ODcgMjYuODE5IDI2LjgxOXoiLz48cGF0aCBmaWxsPSIjZWNiMjJlIiBkPSJNMTYxLjMyIDIwMS41NWMxNC44MzIgMCAyNi44MiAxMS45ODcgMjYuODIgMjYuODE4cy0xMS45ODggMjYuODItMjYuODIgMjYuODJjLTE0LjgzMSAwLTI2LjgxOC0xMS45ODgtMjYuODE4LTI2LjgyVjIwMS41NXptMC0xMy40MWMtMTQuODMxIDAtMjYuODE4LTExLjk4OC0yNi44MTgtMjYuODJjMC0xNC44MzEgMTEuOTg3LTI2LjgxOCAyNi44MTktMjYuODE4aDY3LjI1YzE0LjgzMiAwIDI2LjgyIDExLjk4NyAyNi44MiAyNi44MTlzLTExLjk4OCAyNi44MTktMjYuODIgMjYuODE5eiIvPjwvc3ZnPg==","notion":"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNTYgMjY4IiBjb2xvcj0iIzUwNjE3YSI+PHBhdGggZmlsbD0iI2ZmZiIgZD0iTTE2LjA5MiAxMS41MzhMMTY0LjA5LjYwOGMxOC4xNzktMS41NiAyMi44NS0uNTA4IDM0LjI4IDcuODAxbDQ3LjI0MyAzMy4yODJDMjUzLjQwNiA0Ny40MTQgMjU2IDQ4Ljk3NSAyNTYgNTUuMjA3djE4Mi41MjdjMCAxMS40MzktNC4xNTUgMTguMjA1LTE4LjY5NiAxOS4yNEw2NS40NCAyNjcuMzc4Yy0xMC45MTMuNTE3LTE2LjExLTEuMDQzLTIxLjgyNS04LjMyN0w4LjgyNiAyMTMuODE0QzIuNTg2IDIwNS40ODcgMCAxOTkuMjU0IDAgMTkxLjk3VjI5LjcyNmMwLTkuMzUyIDQuMTU1LTE3LjE1MyAxNi4wOTItMTguMTg4Ii8+PHBhdGggZD0iTTE2NC4wOS42MDhMMTYuMDkyIDExLjUzOEM0LjE1NSAxMi41NzMgMCAyMC4zNzQgMCAyOS43MjZ2MTYyLjI0NWMwIDcuMjg0IDIuNTg1IDEzLjUxNiA4LjgyNiAyMS44NDNsMzQuNzg5IDQ1LjIzN2M1LjcxNSA3LjI4NCAxMC45MTIgOC44NDQgMjEuODI1IDguMzI3bDE3MS44NjQtMTAuNDA0YzE0LjUzMi0xLjAzNSAxOC42OTYtNy44MDEgMTguNjk2LTE5LjI0VjU1LjIwN2MwLTUuOTExLTIuMzM2LTcuNjE0LTkuMjEtMTIuNjZsLTEuMTg1LS44NTZMMTk4LjM3IDguNDA5QzE4Ni45NC4xIDE4Mi4yNy0uOTUyIDE2NC4wOS42MDhNNjkuMzI3IDUyLjIyYy0xNC4wMzMuOTQ1LTE3LjIxNiAxLjE1OS0yNS4xODYtNS4zMjNMMjMuODc2IDMwLjc3OGMtMi4wNi0yLjA4Ni0xLjAyNi00LjY5IDQuMTYzLTUuMjA3bDE0Mi4yNzQtMTAuMzk1YzExLjk0Ny0xLjA0MyAxOC4xNyAzLjEyIDIyLjg0MiA2Ljc1OGwyNC40MDEgMTcuNjhjMS4wNDMuNTI1IDMuNjM4IDMuNjM3LjUxNyAzLjYzN0w3MS4xNDYgNTIuMDk1em0tMTYuMzYgMTgzLjk1NFY4MS4yMjJjMC02Ljc2NyAyLjA3Ny05Ljg4NyA4LjMtMTAuNDEzTDIzMC4wMiA2MC45M2M1LjcyNC0uNTE3IDguMzEgMy4xMiA4LjMxIDkuODc5djE1My45MTdjMCA2Ljc2Ny0xLjA0NCAxMi40OS0xMC4zODcgMTMuMDA4bC0xNjEuNDg3IDkuMzYxYy05LjM0My41MTctMTMuNDg5LTIuNTk0LTEzLjQ4OS0xMC45MjFNMjEyLjM3NyA4OS41M2MxLjAzNCA0LjY4MSAwIDkuMzYyLTQuNjgxIDkuODk3bC03Ljc4MyAxLjU0MnYxMTQuNDA0Yy02Ljc1OCAzLjYzNy0xMi45ODEgNS43MTUtMTguMTggNS43MTVjLTguMzA4IDAtMTAuMzg2LTIuNjA0LTE2LjYwOS0xMC4zOTZsLTUwLjg5OC04MC4wNzl2NzcuNDc2bDE2LjEgMy42NDZzMCA5LjM2Mi0xMi45ODkgOS4zNjJsLTM1LjgxNCAyLjA3N2MtMS4wNDMtMi4wODYgMC03LjI4NCAzLjYzLTguMzE4bDkuMzUxLTIuNTk1VjEwOS44MjNsLTEyLjk4LTEuMDUyYy0xLjA0NC00LjY4IDEuNTUtMTEuNDM5IDguODI2LTExLjk2NWwzOC40MjYtMi41ODVsNTIuOTU4IDgxLjExM3YtNzEuNzZsLTEzLjQ5OC0xLjU1MmMtMS4wNDMtNS43MzMgMy4xMTEtOS44OTYgOC4zLTEwLjQwNHoiLz48L3N2Zz4="};
// Praxis Plugins Enterprise Governance — Unified Console Source Module (v0.3.4)
// Single entry: Security & Governance -> Plugin Management (/plugins)
// Uses host.request({ audience: "praxis-plugins", ... }) for trusted authenticated requests (A01).

const AUDIENCE = "praxis-plugins";
const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];

const COPY = {
  "zh-CN": {
    title: "插件管理",
    desc: "管理插件发布与员工授权。员工在编程工作台的插件市场安装和使用。",
    tabAll: "全部插件",
    tabPending: "待我处理",
    tabSkill: "Skill",
    tabMCP: "MCP",
    tabSaaS: "SaaS",
    tabVersions: "企业包与版本",
    tabWebTools: "联网工具",
    tabWorkflows: "审批工作流",
    tabAudit: "审计记录",
    policyBtn: "接入策略",
    previewBtn: "权限预览",
    approve: "批准",
    block: "禁用",
    reject: "驳回",
    savePolicy: "保存接入策略",
    close: "关闭",
    strictLabel: "启用严格白名单（仅允许已批准的插件与 Skill）",
    customMCPLabel: "允许普通成员自行接入外部自定义 MCP URL",
    oauthLabel: "SaaS 插件强制使用企业预配 OAuth 授权",
    emptyRequests: "当前没有待处理的接入申请。",
    emptyCatalog: "当前条件下没有插件记录。",
    emptyAudit: "暂无审计记录。",
    approved: "已启用",
    blocked: "已禁用",
    pending: "待审批",
    rejected: "已驳回",
    rowsPerPage: "每页行数",
    previous: "上一页",
    next: "下一页",
    pageSummary: (s, e, total) => `第 ${s}-${e} 条 · 共 ${total} 条`,
    pageNumber: (p, pages) => `第 ${p} / ${pages} 页`,
    rulesTitle: "授权规则（全员 / 组织 / 角色 / 员工）",
    addRule: "添加规则",
    deleteRule: "移除",
    previewTitle: "员工权限预览",
    previewRun: "执行判定",
    allowedToolsPrompt:
      "请输入明确允许调用的工具列表（逗号分隔，禁止留空或使用 *）：",
    rejectReasonPrompt: "请输入驳回原因（必填）：",
  },
  "en-US": {
    title: "Plugin Management",
    desc: "Unified governance for Skills, plugin bundles, MCP servers, and SaaS connectors with approvals, authorization rules, and audit.",
    tabAll: "All plugins",
    tabPending: "Pending review",
    tabSkill: "Skills",
    tabMCP: "MCP",
    tabSaaS: "SaaS",
    tabVersions: "Packages & Versions",
    tabWebTools: "Web Tools",
    tabWorkflows: "Workflows",
    tabAudit: "Audit log",
    policyBtn: "Access policy",
    previewBtn: "Access preview",
    approve: "Approve",
    block: "Disable",
    reject: "Reject",
    savePolicy: "Save policy",
    close: "Close",
    strictLabel: "Enforce strict enterprise allowlist",
    customMCPLabel: "Allow non-admin members to connect custom MCP URLs",
    oauthLabel: "Require enterprise OAuth for SaaS connectors",
    emptyRequests: "No pending access requests.",
    emptyCatalog: "No plugin records match.",
    emptyAudit: "No audit records.",
    approved: "Enabled",
    blocked: "Disabled",
    pending: "Pending",
    rejected: "Rejected",
    rowsPerPage: "Rows per page",
    previous: "Previous",
    next: "Next",
    pageSummary: (s, e, total) => `${s}-${e} of ${total}`,
    pageNumber: (p, pages) => `Page ${p} / ${pages}`,
    rulesTitle: "Authorization rules (All / Org / Role / User)",
    addRule: "Add rule",
    deleteRule: "Remove",
    previewTitle: "Employee access preview",
    previewRun: "Evaluate",
    allowedToolsPrompt:
      "Enter explicit allowed tools (comma-separated, non-empty, no wildcard *):",
    rejectReasonPrompt: "Enter rejection reason (required):",
  },
  "ja-JP": {
    title: "プラグイン管理",
    desc: "Skill・プラグイン・MCP・SaaS を一元管理し、承認・認可ルール・監査ログを統制します。",
    tabAll: "すべて",
    tabPending: "承認待ち",
    tabSkill: "Skill",
    tabMCP: "MCP",
    tabSaaS: "SaaS",
    tabVersions: "企業パッケージ",
    tabWebTools: "Webツール",
    tabWorkflows: "ワークフロー",
    tabAudit: "監査ログ",
    policyBtn: "接続ポリシー",
    previewBtn: "権限プレビュー",
    approve: "承認",
    block: "無効化",
    reject: "却下",
    savePolicy: "ポリシーを保存",
    close: "閉じる",
    strictLabel: "厳格な企業許可リストを有効化",
    customMCPLabel: "一般メンバーによるカスタム MCP URL 接続を許可",
    oauthLabel: "SaaS プラグインに企業 OAuth を必須化",
    emptyRequests: "承認待ちの申請はありません。",
    emptyCatalog: "該当するプラグインがありません。",
    emptyAudit: "監査ログがありません。",
    approved: "公開中",
    blocked: "無効",
    pending: "承認待ち",
    rejected: "却下",
    rowsPerPage: "表示件数",
    previous: "前へ",
    next: "次へ",
    pageSummary: (s, e, total) => `${s}-${e} / ${total} 件`,
    pageNumber: (p, pages) => `${p} / ${pages} ページ`,
    rulesTitle: "認可ルール（全員 / 組織 / ロール / ユーザー）",
    addRule: "ルール追加",
    deleteRule: "削除",
    previewTitle: "従業員権限プレビュー",
    previewRun: "判定を実行",
    allowedToolsPrompt:
      "許可するツール名をカンマ区切りで入力してください（空欄・* 不可）：",
    rejectReasonPrompt: "却下理由を入力してください（必須）：",
  },
};

function tOf(host) {
  const loc = host && typeof host.locale === "string" ? host.locale : "zh-CN";
  return COPY[loc] || COPY["zh-CN"];
}

async function apiRequest(host, path, init) {
  let res;
  if (host && typeof host.request === "function") {
    res = await host.request({
      audience: AUDIENCE,
      path,
      init: {
        ...init,
        headers: {
          "Content-Type": "application/json",
          ...(init && init.headers ? init.headers : {}),
        },
      },
    });
  } else {
    res = await window.fetch(path, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        ...(init && init.headers ? init.headers : {}),
      },
    });
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.message || data.error || `HTTP ${res.status}`);
  }
  return data;
}

function el(tag, attrs, ...children) {
  const node = document.createElement(tag);
  if (attrs) {
    for (const [k, v] of Object.entries(attrs)) {
      if (k === "style" && typeof v === "object") Object.assign(node.style, v);
      else if (k === "className") node.className = v;
      else if (k === "disabled" || k === "checked") node[k] = Boolean(v);
      else if (k.startsWith("on") && typeof v === "function")
        node.addEventListener(k.slice(2).toLowerCase(), v);
      else if (v !== undefined && v !== null) node.setAttribute(k, String(v));
    }
  }
  for (const ch of children) {
    if (ch === null || ch === undefined || ch === false) continue;
    node.append(typeof ch === "string" ? document.createTextNode(ch) : ch);
  }
  return node;
}

function packageAssessment(v) {
  const scan = v.static_report;
  const ai = v.ai_report;
  const blocked = scan?.passed === false || scan?.blocking_count > 0;
  const complete = !!(
    v.package_sha256 &&
    scan?.passed &&
    scan.package_sha256 === v.package_sha256 &&
    ai?.complete &&
    ai.package_sha256 === v.package_sha256 &&
    ai.purpose?.trim() &&
    ai.request_id?.trim() &&
    ai.input_tokens > 0 &&
    ai.output_tokens > 0 &&
    ai.evidence_refs?.length &&
    JSON.stringify(v.manifest?.tools || []) ===
      JSON.stringify(ai.read_write_scope || [])
  );
  const ready = v.status === "analyzed" && !blocked && complete;
  const failed = v.status === "analysis_failed" && !blocked;
  const state = blocked
    ? "静态阻断"
    : failed
      ? "AI 分析失败"
      : ready
        ? "可审批"
        : v.status === "pending_analysis"
          ? "等待分析"
          : { published: "已发布", rejected: "已驳回", revoked: "已撤销" }[
              v.status
            ] || "报告不完整";
  return { ready, failed, blocked, state };
}

function packageReport(v) {
  const { blocked, failed, state } = packageAssessment(v);
  const scan = v.static_report || {};
  const ai = v.ai_report || {};
  const manifest = v.manifest || {};
  const mcp = manifest.import?.mcp;
  const risk = blocked ? "critical" : ai.complete ? ai.risk_level : "unknown";
  const title =
    { critical: "严重", high: "高风险", medium: "中风险", low: "低风险" }[
      risk
    ] || "未评级";
  const color =
    blocked || risk === "critical" || risk === "high"
      ? "#b42318"
      : risk === "low"
        ? "#027a48"
        : "#92400e";
  const list = (label, values, empty = "未声明") =>
    el(
      "p",
      null,
      el("b", null, label + " · "),
      values?.length ? values.join("、") : empty,
    );
  const reasons = {
    shell_pipe_exec: "下载后直接执行脚本",
    sensitive_host_path: "访问敏感文件",
    prompt_override_attack: "尝试覆盖提示指令",
    dynamic_eval: "动态执行代码",
    hardcoded_secret_marker: "疑似硬编码凭据",
  };
  return el(
    "details",
    {
      className: "pg-report",
    },
    el(
      "summary",
      { style: { cursor: "pointer", fontWeight: 600, color } },
      state + " · " + title,
    ),
    blocked &&
      el("p", null, "静态检查未通过，未调用 AI。修复命中项后提交新版本。"),
    failed &&
      el(
        "p",
        null,
        "未取得可核验的 AI 报告，请检查模型连接或运行凭据后重新分析。",
      ),
    el("strong", null, "权限与访问范围"),
    list(
      "声明工具",
      manifest.tools,
      mcp ? "以部署允许清单和本人授权为限" : "未声明",
    ),
    list("组件", manifest.components),
    list("依赖", manifest.dependencies),
    list("密钥用途", [
      ...Object.keys(mcp?.env || {}),
      ...Object.keys(mcp?.headers || {}),
    ]),
    list("外部主机", ai.outbound_hosts, "无分析记录"),
    list("敏感数据", ai.sensitive_data, "无分析记录"),
    el("strong", null, "风险项与依据"),
    ...(scan.findings || []).map((f) =>
      el(
        "div",
        { style: { color: f.severity === "blocking" ? "#b42318" : "#92400e" } },
        (reasons[f.rule] || f.rule) +
          " · " +
          f.severity +
          " · " +
          f.file +
          " " +
          (/^L[0-9]+$/.test(f.evidence) ? f.evidence : ""),
      ),
    ),
    list("未覆盖文件", scan.uncovered_files, scan.passed ? "无" : "未确认"),
    ai.complete &&
      el(
        "div",
        null,
        el("p", null, ai.purpose),
        list("AI 引用", ai.evidence_refs),
        ai.version_diff && el("p", null, "版本变化 · " + ai.version_diff),
        el("p", null, "模型 · " + ai.model + " · 请求 " + ai.request_id),
      ),
    v.package_sha256 && el("code", null, "SHA256 " + v.package_sha256),
  );
}

const styles = `
.pg-admin{--accent:var(--praxis-action,#2554ce);--line:var(--praxis-border,#dce4ef);--muted:var(--praxis-secondary,#475569);color:var(--praxis-text,#13233b);font:inherit;font-size:14px;line-height:1.55;min-width:0}
.pg-admin *{box-sizing:border-box}
.pg-admin h1,.pg-admin h2,.pg-admin h3,.pg-admin p{margin:0}
.pg-admin h1{font-size:22px}.pg-admin h2{font-size:19px}.pg-admin h3{font-size:15px}
.pg-admin small,.pg-admin .pg-muted{font-size:13px;color:var(--muted)}
.pg-admin .pg-row,.pg-admin .pg-bar{display:flex;align-items:center;flex-wrap:wrap;gap:10px}
.pg-admin .pg-bar{justify-content:space-between}
.pg-admin .pg-stack{display:grid;grid-template-columns:minmax(0,1fr);align-content:start;gap:16px}
.pg-admin :is(button:where(:not([role=tab],praxis-tip button,praxis-choice button)),input:not([type=checkbox]):where(:not(praxis-choice input)),textarea,select){font:inherit;line-height:1.45;padding:8px 12px;min-height:38px;border:1px solid var(--line);border-radius:8px;background:white;color:inherit;max-width:100%;min-width:0}
.pg-admin button:where(:not([role=tab],praxis-tip button,praxis-choice button)),.pg-admin summary{cursor:pointer;font-weight:550}
.pg-admin button:hover{color:var(--accent);background:#f1f6ff}
.pg-admin button:disabled{opacity:.55;cursor:default}
.pg-admin button.pg-primary{background:var(--accent);color:white;border-color:var(--accent)}
.pg-admin button.pg-link{color:var(--accent);border:0;background:transparent;padding:4px}
.pg-admin .pg-danger,.pg-admin [role=alert]{color:#b42318}
.pg-admin :focus-visible{outline:2px solid var(--accent);outline-offset:2px}
.pg-admin .pg-tabs{display:flex;gap:20px;border-bottom:1px solid var(--line);overflow:auto}
.pg-admin .pg-tabs button{white-space:nowrap;border-radius:0;border:none;border-bottom:2px solid transparent;background:none;color:var(--muted);padding:12px 2px}
.pg-admin .pg-tabs button[aria-pressed=true]{color:var(--accent);border-color:currentColor}
.pg-admin .pg-card{background:white;border:1px solid var(--line);border-radius:12px;overflow:hidden}
.pg-admin .pg-pad{padding:16px 20px}
.pg-admin .pg-list{overflow:auto}
.pg-admin table{border-collapse:collapse;text-align:left;font-size:14px;width:100%}
.pg-admin th{font-size:13px;color:var(--muted);background:#f6f8fc;white-space:nowrap}
.pg-admin td,.pg-admin th{padding:12px 18px;border-top:1px solid var(--line);overflow-wrap:anywhere}
.pg-admin td:last-child,.pg-admin th:last-child{text-align:right}
.pg-admin td:first-child{min-width:160px}
.pg-admin tbody tr:hover{background:#f8faff}
.pg-admin .pg-field{display:grid;min-width:0;gap:6px;font-weight:550}
.pg-admin .pg-field>*{font-weight:400}
.pg-admin dialog{margin:auto;border:1px solid var(--line);border-radius:16px;padding:0;width:min(640px,94vw);max-height:88dvh;color:inherit;overflow:auto;box-shadow:0 20px 64px #10203426}
.pg-admin dialog::backdrop{background:#12294740}
.pg-admin .pg-top{position:sticky;top:0;background:white;z-index:3;border-bottom:1px solid var(--line);padding:18px 22px}
.pg-admin .pg-block{padding:18px 0;border-bottom:1px solid var(--line);overflow-wrap:anywhere}
.pg-admin .pg-empty{text-align:center;padding:42px 16px;color:var(--muted)}
.pg-admin pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#f6f8fc;padding:12px;border-radius:8px}
.pg-admin .pg-ok{color:#06734b}
.pg-admin input[type=checkbox]{accent-color:var(--accent)}
.pg-admin {
  --line: var(--praxis-line, #dce3ed);
  --muted: var(--praxis-secondary, #50617a);
  --edge: var(--praxis-input, #b9c5d6);
  color: var(--praxis-ink, #17243b);
  font-family: var(--praxis-font, system-ui);
  padding: 28px 32px;
  container-type: inline-size;
}
.pg-admin .pg-page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 14px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}
.pg-admin .pg-page-header h1 {
  font-size: 24px;
  line-height: 32px;
  letter-spacing: -0.012em;
  font-weight: 650;
}
.pg-admin .pg-page-header .pg-row {
  gap: 8px;
}
.pg-admin .pg-icon {
  display: inline-block;
  flex: none;
  vertical-align: middle;
}
.pg-admin .pg-command {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  font-size: 14px;
  font-weight: 600;
  min-height: 40px;
  padding: 8px 15px;
  box-shadow: var(--praxis-panel-shadow);
}
.pg-admin .pg-command.pg-refresh {
  background: transparent;
  border-color: transparent;
  box-shadow: none;
  color: var(--muted);
}
.pg-admin .pg-command.pg-refresh:hover {
  background: white;
  color: var(--accent);
}
.pg-admin .pg-command.pg-primary {
  margin-left: auto;
  box-shadow: 0 2px 4px #2554ce25;
}
.pg-admin .pg-command.pg-primary:hover {
  background: var(--praxis-hover);
}
.pg-admin .pg-toolbar,
.pg-admin .pg-tile,
.pg-admin .pg-directory > .pg-empty {
  border: 1px solid var(--line);
  background: #fff;
  border-radius: var(--praxis-panel-radius, 12px);
  box-shadow: var(--praxis-panel-shadow);
}
.pg-admin .pg-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  padding: 12px 16px;
  margin-bottom: 16px;
}
.pg-admin .pg-search {
  display: flex;
  position: relative;
  align-items: center;
  flex: 1 1 220px;
  max-width: 420px;
  min-width: 0;
}
.pg-admin .pg-search img {
  position: absolute;
  left: 12px;
  pointer-events: none;
}
.pg-admin .pg-search input {
  width: 100%;
  padding-left: 34px;
}
.pg-admin .pg-search input,
.pg-admin .pg-toolbar .pr-choice input {
  height: 40px;
  border-color: var(--edge);
  font-size: 13px;
  box-shadow: 0 1px 2px #17243b08;
}
.pg-admin .pg-filter {
  position: relative;
  display: flex;
  align-items: center;
  min-width: 0;
}
.pg-admin .pg-filter img {
  position: absolute;
  right: 11px;
  pointer-events: none;
}
.pg-admin .pg-filter praxis-choice {
  min-width: 134px;
  width: 100%;

}
.pg-admin .pg-catalog {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 318px), 1fr));
  gap: 16px;
}
.pg-admin .pg-tile {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 18px 20px 0;
  transition:
    border-color 0.15s,
    box-shadow 0.15s;
}
.pg-admin .pg-tile:hover,
.pg-admin .pg-tile:focus-within {
  border-color: #afc1e7;
  box-shadow: 0 3px 10px #17243b0a;
}
.pg-admin .pg-tile-head {
  display: flex;
  align-items: center;
  gap: 12px;
}
.pg-admin .pg-logo {
  width: 42px;
  height: 42px;
  display: grid;
  place-items: center;
  flex: none;
  border-radius: 10px;
  background: #f6f8fc;
  border: 1px solid #e7ecf4;
}
.pg-admin .pg-logo img {
  object-fit: contain;
}
.pg-admin .pg-tile-name {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}
.pg-admin .pg-tile h3 {
  font-size: 16px;
  line-height: 23px;
  font-weight: 650;
}
.pg-admin .pg-tile small {
  font-size: 12px;
  line-height: 18px;
  color: var(--praxis-meta);
}
.pg-admin .pg-tile p {
  font-size: 14px;
  color: var(--muted);
  line-height: 22px;
  overflow-wrap: anywhere;
  margin: 14px 0 18px;
  flex: 1;
}
.pg-admin .pg-release-state {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
  align-self: flex-start;
  white-space: nowrap;
  padding: 3px 9px;
  border-radius: 20px;
  border: 1px solid var(--line);
  font-size: 12px;
  line-height: 18px;
  font-weight: 600;
  color: var(--muted);
}
.pg-admin .pg-release-state::before {
  content: "";
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.75;
}
.pg-admin .pg-release-state.approved {
  background: #edf6f2;
  color: var(--praxis-success);
  border-color: #b7dfce;
}
.pg-admin .pg-release-state.pending_review {
  background: #fff6ea;
  color: var(--praxis-warning);
  border-color: #f6d1a4;
}
.pg-admin .pg-tile-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-height: 50px;
  border-top: 1px solid #e8edf5;
}
.pg-admin .pg-tile-foot button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  background: transparent;
  border: 0;
  padding: 6px 0;
  font-size: 13px;
  color: var(--muted);
}
.pg-admin .pg-tile-foot button:last-child {
  color: var(--accent);
  font-weight: 600;
  flex-shrink: 0;
  gap: 3px;
}
.pg-admin .pg-tile-foot button:hover {
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.pg-admin .pg-directory > .pg-pad {
  padding-inline: 0;
}
@container (max-width:650px) {
  .pg-admin .pg-search {
    flex-basis: 100%;
    max-width: none;
  }
  .pg-admin .pg-filter {
    flex: 1;
  }
  .pg-admin .pg-filter praxis-choice {
    min-width: 0;
  }
}
@media (max-width: 760px) {
  .pg-admin {
    padding: 18px 16px;
  }
  .pg-admin .pg-pad {
    padding: 12px;
  }
  .pg-admin .pg-tabs {
    gap: 14px;
  }
  .pg-admin .pg-page-header {
    align-items: center;
    gap: 6px;
  }
  .pg-admin .pg-command {
    padding-inline: 9px;
    font-size: 13px;
  }
  .pg-admin .pg-toolbar {
    padding: 12px;
    gap: 8px;
  }
  .pg-admin .pg-tile {
    padding: 16px 16px 0;
  }
  .pg-admin .pg-tile-head {
    gap: 9px;
  }
  .pg-admin .pg-catalog {
    gap: 12px;
  }
}
@container (max-width:365px) {
  .pg-admin .pg-toolbar .pg-command {
    width: 100%;
  }
  .pg-admin .pg-tile-head {
    flex-wrap: wrap;
  }
}
.pg-admin .pg-review-toolbar {
  border: 0;
  border-radius: 0;
  box-shadow: none;
  margin: 0;
  padding: 10px 14px;
}
.pg-admin .pg-review-toolbar small {
  margin-left: auto;
}
.pg-admin .pg-review-table :is(td, th) {
  font-size: 13px;
  padding: 10px 12px;
  text-align: left;
  vertical-align: middle;
  line-height: 20px;
}
.pg-admin .pg-review-table td:first-child {
  min-width: 0;
}
.pg-admin .pg-review-table strong {
  display: block;
  max-width: clamp(150px, 20vw, 360px);
  text-overflow: ellipsis;
  overflow: hidden;
}
.pg-admin .pg-review-table tbody tr {
  cursor: pointer;
}
.pg-admin .pg-review-table tbody tr:hover {
  background: var(--praxis-subtle);
}
.pg-admin .pg-review-table td:last-child {
  padding-block: 6px;
}
.pg-admin .pg-review-table .pg-link {
  font-size: 13px;
  min-height: 36px;
  font-weight: 600;
}
.pg-admin .pg-review-table .pg-link:hover {
  background: var(--praxis-selection);
}
.pg-admin .pg-review-table .pg-row {
  flex-wrap: nowrap;
}
.pg-admin .pg-release-state.waiting {
  background: var(--praxis-subtle);
}
.pg-admin .pg-release-state.error {
  color: var(--praxis-danger);
  background: #fff1f2;
  border-color: #f4c3c9;
}
.pg-admin .pg-release-state.review {
  color: var(--praxis-warning);
  background: #fff6ea;
  border-color: #f6d1a4;
}
@container (max-width:720px) {
  .pg-admin .pg-review-table tr :is(td, th):nth-child(2),
  .pg-admin .pg-review-table tr :is(td, th):nth-child(4),
  .pg-admin .pg-review-table tr :is(td, th):nth-child(5) {
    display: none;
  }
}
@container (max-width:550px) {
  .pg-admin .pg-review-table tr :is(td, th):nth-child(3) {
    display: none;
  }
  .pg-admin .pg-review-table strong {
    max-width: clamp(85px, 30cqw, 155px);
  }
  .pg-admin .pg-review-table .pg-row {
    flex-direction: column;
    align-items: start;
    gap: 0;
  }
  .pg-admin .pg-review-table :is(td, th) {
    padding-inline: 7px;
  }
  .pg-admin .pg-review-table .pg-link {
    min-height: 30px;
  }
}

.pg-admin .pg-directory,
.pg-admin .pg-card {
  container-type: inline-size;
}
.pg-admin .pg-tile {
  cursor: pointer;
  padding: 16px 18px 0;
}
.pg-admin .pg-tile p {
  margin: 12px 0 14px;
  font-size: 13px;
}
.pg-admin .pg-tile-foot {
  min-height: 44px;
}
.pg-admin .pg-tile.pg-selected {
  border-color: var(--accent);
  box-shadow: 0 0 0 1px var(--accent);
  background: #f8faff;
}
.pg-admin tr[data-record] {
  cursor: pointer;
}
.pg-admin tr.pg-selected {
  background: var(--praxis-selection, #edf3ff);
  box-shadow: inset 3px 0 var(--accent);
}
.pg-admin .pg-audit-table :is(td, th) {
  font-size: 13px;
  padding: 9px 14px;
  text-align: left;
}
.pg-admin .pg-audit-table :is(td, th):last-child {
  white-space: nowrap;
  text-align: right;
}
.pg-admin .pg-audit-table td:is(:nth-child(3), :nth-child(4)) {
  max-width: 16em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.pg-admin .pg-release-state.blocked {
  background: #fff2f1;
  color: #b42318;
}
.pg-admin.pg-inspect {
  padding: 0;
  overflow-wrap: anywhere;
}
.pg-inspect .praxis-inspector-header {
  align-items: center;
}
.pg-inspect .praxis-inspector-header h2 {
  display: flex;
  gap: 10px;
  align-items: center;
  font-size: 17px;
  font-weight: 650;
}
.pg-inspect button.praxis-inspector-collapse {
  min-height: 30px;
  padding: 4px 9px;
  font-size: 12px;
  color: var(--muted);
}
.pg-inspect .praxis-inspector-body > * {
  flex-shrink: 0;
}
.pg-inspect .pg-tabs {
  margin-top: -14px;
  justify-content: space-between;
  gap: 6px;
}
.pg-inspect .pg-tabs button {
  font-size: 13px;
}
.pg-inspect h3,
.pg-admin dialog h3 {
  font-weight: 650;
  font-size: 14px;
}
.pg-inspect .pg-stack,
.pg-admin dialog .pg-stack {
  gap: 14px;
}
.pg-inspect p {
  color: var(--muted);
  line-height: 1.7;
}
.pg-inspect .pg-facts {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 10px 24px;
  background: var(--praxis-subtle, #f6f8fc);
  border-radius: 8px;
  padding: 14px 16px;
  margin: 0;
  font-size: 13px;
}
.pg-inspect dt {
  color: var(--muted);
}
.pg-inspect dd {
  margin: 0;
  font-weight: 550;
}
.pg-admin .pg-divider {
  padding-top: 16px;
  border-top: 1px solid var(--line);
}
.pg-admin .pg-divider:not(.pg-bar) {
  display: grid;
  gap: 10px;
}
.pg-inspect .pg-tools,
.pg-admin .pg-checks,
.pg-admin .pg-flow {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.pg-inspect .pg-tools code,
.pg-admin .pg-flow span {
  padding: 4px 8px;
  border-radius: 5px;
  font-size: 12px;
  background: #f1f5fb;
  color: #30466a;
  max-width: 100%;
}
.pg-admin .pg-checks {
  gap: 10px 16px;
}
.pg-admin .pg-checks label,
.pg-admin .pg-settings > label,
.pg-inspect .pg-rules label:not(.pg-field) {
  display: flex;
  align-items: center;
  gap: 7px;
  font-weight: 400;
  cursor: pointer;
}
.pg-admin input[type="checkbox"] {
  width: 16px;
  height: 16px;
  margin: 0;
  flex: none;
}
.pg-admin .pg-columns {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(150px, 100%), 1fr));
  gap: 12px;
}
.pg-admin .pg-field {
  font-size: 13px;
  color: var(--muted);
}
.pg-admin .pg-field :is(input, textarea, select) {
  font-weight: 400;
  width: 100%;
  color: var(--praxis-ink);
  border-color: var(--edge);
}
.pg-admin .pg-field textarea {
  resize: vertical;
  font-family: monospace;
}
.pg-admin .pg-field input[type="file"] {
  padding: 18px;
  background: #f7faff;
  border-style: dashed;
}
.pg-inspect .pg-empty {
  padding: 24px 12px;
  background: #f7f9fc;
  font-size: 13px;
  border-radius: 8px;
}
.pg-inspect .pg-stack:empty,
.pg-inspect .pg-row:empty,
.pg-inspect .pg-result:empty {
  display: none;
}
.pg-inspect .pg-result:not(:empty) {
  padding: 14px;
  border-radius: 8px;
  background: #fff1ef;
  color: #b42318;
}
.pg-inspect .pg-result[data-allowed="true"] {
  background: #edf8f3;
  color: #047857;
}
.pg-inspect details {
  border-block: 1px solid var(--line);
  padding: 12px 0;
  font-size: 13px;
}
.pg-inspect details + details {
  margin-top: -15px;
}
.pg-inspect details[open] summary {
  margin-bottom: 12px;
}
.pg-inspect .pg-report > strong {
  display: block;
  margin: 15px 0 6px;
  font-size: 14px;
}
.pg-inspect .pg-report p {
  margin: 5px 0;
}
.pg-inspect .pg-report b {
  font-weight: 500;
}
.pg-inspect .pg-report code {
  display: block;
  margin-top: 12px;
  color: var(--muted);
  font-size: 12px;
}
.pg-inspect pre {
  margin: 0;
  font-size: 12px;
}
.pg-inspect .pg-stack > .pg-primary,
.pg-admin .pg-settings > .pg-primary {
  justify-self: end;
}
.pg-admin button.pg-danger {
  border-color: #f1c7c5;
  font-size: 13px;
  color: #b42318;
}
.pg-admin button.pg-danger:hover {
  background: #fff2f1;
}
.pg-admin dialog .pg-top {
  padding: 16px 24px;
  border: 0;
}
.pg-admin dialog .pg-close {
  font-size: 22px;
  color: var(--muted);
  padding: 0;
  width: 32px;
  min-height: 32px;
  border: 0;
}
.pg-admin dialog > .pg-stack {
  padding: 0 24px 24px;
  gap: 20px;
}
.pg-admin dialog .pg-tabs button {
  padding: 10px 2px;
}
.pg-admin .pg-settings > label,
.pg-admin .pg-import[data-source="market"] > .pg-bar,
.pg-admin .pg-reviewers > .pg-bar {
  border-bottom: 1px solid var(--line);
  padding: 4px 0 16px;
}
.pg-admin .pg-reviewers > .pg-bar {
  padding: 6px 0;
}
.pg-admin .pg-reviewers:empty {
  display: none;
}
.pg-admin .pg-import .pg-row {
  flex: 1;
  min-width: min(100%, 210px);
}
.pg-admin .pg-import .pg-row > div:last-child {
  flex: 1;
}
.pg-admin .pg-import .pg-divider button {
  margin-left: auto;
}
@container (max-width:840px) {
  .pg-admin .pg-audit-table :is(th, td):nth-child(4),
  .pg-admin .pg-review-table :is(th, td):nth-child(5) {
    display: none;
  }
  .pg-admin .pg-audit-table td:nth-child(3) {
    max-width: 24cqw;
  }
}
@container (max-width:600px) {
  .pg-admin .pg-audit-table :is(th, td):is(:first-child, :nth-child(5)) {
    display: none;
  }
  .pg-admin .pg-audit-table :is(td, th) {
    padding: 8px;
  }
  .pg-admin .pg-audit-table td:nth-child(3) {
    max-width: 36cqw;
  }
  .pg-admin .pg-review-toolbar small {
    display: none;
  }
}
@container (max-width:365px) {
  .pg-inspect .pg-tabs button {
    font-size: 12px;
    padding-inline: 0;
  }
  .pg-inspect .pg-tabs {
    gap: 4px;
  }
}
@media (max-width: 520px) {
  .pg-admin dialog > .pg-stack {
    padding: 0 16px 16px;
  }
  .pg-admin dialog .pg-tabs {
    gap: 12px;
  }
  .pg-admin dialog .pg-tabs button {
    font-size: 12px;
  }
}

.pg-admin .pg-list tr.pg-selected td {
  background-color: var(--praxis-selection, #edf3ff) !important;
}
.pg-admin .pg-list tr.pg-selected td:first-child {
  box-shadow: inset 3px 0 var(--accent);
}
.pg-admin .pg-audit-table button.pg-link {
  min-height: 30px;
}
@container (max-width:450px) {
  .pg-admin .pg-tile-head {
    flex-wrap: wrap;
  }
  .pg-admin .pg-tile-name {
    min-width: min(140px, 100%);
  }
  .pg-admin .pg-review-table td:first-child strong {
    max-width: 24cqw;
  }
}
.pg-admin .pg-connection {
  padding: 12px 16px;
  color: var(--muted);
  background: var(--praxis-hover, #f4f7fc);
  border-left: 3px solid var(--accent);
  line-height: 1.55;
}
.pg-admin .pg-tile-foot button.pg-employee-action {
  min-height: 30px;
  padding: 4px 16px;
  color: white;
  background: var(--accent);
  border-radius: 7px;
}
.pg-admin .pg-tile-foot button.pg-employee-action:disabled {
  color: var(--muted);
  background: #eef2f7;
  cursor: not-allowed;
}

.pg-admin dialog.pg-confirm { width: min(420px, 94vw); padding: 24px; }
.pg-admin .pg-confirm .pg-row { justify-content: flex-end; }
.pg-admin input[type=file]::file-selector-button {
  background: #edf3ff; color: #1557d6; border: 0; padding: 5px 12px;
  margin-right: 12px; border-radius: 6px; cursor: pointer;
}

`;
const fieldInput = ({ multiline, className = "", ...attrs }) =>
  el(multiline ? "textarea" : "input", {
    ...attrs,
    className: attrs.type === "checkbox" ? "praxis-check" : className,
  });
const box = (cls, ...nodes) => el("div", { className: cls }, ...nodes);
const stack = (...nodes) => box("pg-stack", ...nodes);
const row = (...nodes) => box("pg-row", ...nodes);
const bar = (...nodes) => box("pg-bar", ...nodes);
const hint = (text) => el("small", null, text);
const field = (name, input) =>
  el("label", { className: "pg-field" }, name, input);
const button = (name, fn, cls = "") =>
  el("button", { type: "button", className: cls, onClick: fn }, name);
function select(label, options, change, value) {
  const node = el("praxis-choice");
  let selected = value ?? Object.keys(options)[0] ?? "";
  let disabled = false;
  function render() {
    node.config = {
      label, value: selected, disabled, clearable: false,
      options: Object.entries(options).map(([value, label]) => ({ value, label })),
      onPick(next) {
        if (!Object.hasOwn(options, next)) return;
        selected = next;
        render();
        change?.(next);
      },
    };
  }
  Object.defineProperties(node, {
    value: { get: () => selected, set(next) { selected = next; render(); } },
    disabled: { get: () => disabled, set(next) { disabled = next; render(); } },
  });
  render();
  return node;
}
const types = {
  skill: "Skill",
  mcp: "MCP",
  saas: "SaaS",
  plugin_bundle: "插件包",
};
const scopes = {
  user: "员工",
  organization: "部门",
  role: "角色",
  all: "全体员工",
};
const sources = {
  user: "members",
  organization: "organizations",
  role: "roles",
};
const actions = {
  use: "使用",
  read: "读取",
  write: "写入",
  auto_invoke: "自动调用",
};
const base = "/api/plugins-management/v1";
const enc = encodeURIComponent;
const isPending = (v) =>
  ["pending_analysis", "analyzed", "analysis_failed"].includes(v.status);
const empty = (text) => box("pg-empty", text);

export function mountPraxisPluginsModule(container, host) {
  return mountPlugins(container, host, false);
}
export function mountEmployeePlugins(container, host) {
  return mountPlugins(container, host, true);
}
function mountPlugins(container, host, employee) {
  const t = tOf(host);
  const get = (path) => apiRequest(host, base + path);
  const send = (path, body, method = "POST") =>
    apiRequest(host, base + path, { method, body: JSON.stringify(body) });
  let tab = "list",
    auditKey = "",
    approvalState = "",
    approvalQuery = "",
    query = "",
    kind = "",
    status = "",
    page = 1,
    limit = 20,
    revision = 0,
    disposed = false;
  let catalog = [],
    versions = [],
    requests = [],
    rules = [],
    audit = [],
    auditTotal = 0;
  const root = el("main", { className: "pg-admin" });
  function confirmAction(message, requireReason = false) {
    return new Promise((resolve) => {
      const modal = el("dialog", { className: "pg-confirm", "aria-label": "确认操作" });
      const reason = fieldInput({ multiline: true, rows: 3, required: true });
      const cancel = button("取消", () => modal.close());
      const submit = button("确认", () => modal.close("ok"), "pg-primary");
      submit.disabled = requireReason;
      reason.addEventListener("input", () => { submit.disabled = !reason.value.trim(); });
      modal.append(stack(
        el("strong", null, "确认操作"),
        el("p", null, message),
        requireReason ? field("停用原因", reason) : null,
        row(cancel, submit),
      ));
      modal.addEventListener("close", () => {
        modal.remove();
        resolve(modal.returnValue === "ok" && (requireReason ? reason.value.trim() : true));
      }, { once: true });
      root.append(modal);
      modal.showModal();
      (requireReason ? reason : cancel).focus();
    });
  }
  const notice = el("div", { "aria-live": "polite" });
  const tabs = el("nav", {
      "data-praxis-tabs": "",
      "aria-label": t.title,
      role: "tablist",
    }),
    content = box("pg-card");
  const dialog = el("dialog", { "aria-label": "插件管理" });
  const body = box("pg-pad pg-stack"),
    feedback = el("div", { "aria-live": "polite" });
  const modalHeading = el("h2");
  const modalClose = button("×", () => dialog.close(), "pg-close");
  modalClose.setAttribute("aria-label", t.close);
  dialog.append(box("pg-top pg-bar", modalHeading, modalClose), feedback, body);
  function panel(label, ...nodes) {
    modalHeading.textContent = label;
    dialog.setAttribute("aria-label", label);
    feedback.hidden = true;
    body.replaceChildren(...nodes);
    if (!dialog.open) dialog.showModal();
    dialog.scrollTop = 0;
  }

  const title = el("h2");
  const paneNotice = el("div", { "aria-live": "polite" });
  const paneBody = box("praxis-inspector-body");
  const pane = el("aside", {
    className: "praxis-inspector-pane pg-admin pg-inspect",
  });
  const collapse = button("收起", closePane, "praxis-inspector-collapse");
  collapse.prepend(icon("collapse"));
  const handle = el("div", {
    className: "praxis-inspector-resizer",
    role: "separator",
    "aria-orientation": "vertical",
    "aria-label": "调整详情宽度",
  });
  const html = document.documentElement;
  const setWidth = (w) =>
    html.style.setProperty(
      "--praxis-inspector-width",
      Math.min(720, Math.max(340, w)) + "px",
    );
  handle.ondblclick = () => setWidth(460);
  handle.onpointerdown = (e) => {
    if (e.button !== 0) return;
    e.preventDefault();
    const start = e.clientX,
      width = pane.offsetWidth;
    handle.setPointerCapture(e.pointerId);
    handle.classList.add("is-dragging");
    handle.onpointermove = (move) => setWidth(width + start - move.clientX);
  };
  handle.onlostpointercapture = () => {
    handle.onpointermove = null;
    handle.classList.remove("is-dragging");
  };
  pane.append(
    handle,
    box("praxis-inspector-header", title, collapse),
    paneNotice,
    paneBody,
  );
  const recordDetails = new WeakMap();
  let selection = "";
  function closePane() {
    if (!pane.isConnected) return;
    const current = content.querySelector(".pg-selected");
    if (pane.contains(document.activeElement))
      current
        ?.querySelector("button:last-child")
        ?.focus({ preventScroll: true });
    current?.classList.remove("pg-selected");
    selection = "";
    pane.remove();
    paneBody.replaceChildren();
    delete html.dataset.praxisInspectorOpen;
  }
  function inspect(id, label, ...nodes) {
    if (disposed) return;
    selection = String(id);
    for (const node of content.querySelectorAll("[data-record]"))
      node.classList.toggle("pg-selected", node.dataset.record === selection);
    title.textContent = label;
    pane.setAttribute("aria-label", label);
    paneNotice.hidden = true;
    paneBody.replaceChildren(...nodes);
    paneBody.scrollTop = 0;
    if (!pane.isConnected) {
      document.body.append(pane);
      html.dataset.praxisInspectorOpen = "true";
    }
  }
  function message(text, error = false) {
    const out = dialog.open ? feedback : pane.isConnected ? paneNotice : notice;
    out.setAttribute("role", error ? "alert" : "status");
    out.className = text ? "pg-pad " + (error ? "" : "pg-ok") : "";
    out.hidden = !text;
    out.textContent = text;
  }
  notice.hidden = feedback.hidden = paneNotice.hidden = true;
  function task(label, fn, cls = "pg-primary") {
    return button(
      label,
      async (event) => {
        const target = event.currentTarget;
        target.disabled = true;
        target.textContent = "处理中…";
        message("");
        try {
          await fn(target);
        } catch (e) {
          message(e.message || String(e), true);
        } finally {
          target.disabled = false;
          target.textContent = label;
        }
      },
      cls,
    );
  }
  async function list(path) {
    const items = [];
    for (let n = 1; ; n++) {
      const data = await get(
        path +
          (path.includes("?") ? "&" : "?") +
          "page=" +
          n +
          "&page_size=100",
      );
      items.push(...(data.items || []));
      if (
        !data.items?.length ||
        !data.total ||
        items.length >= data.total ||
        disposed
      )
        return items;
    }
  }
  // The personal route reads only the employee's authorized catalog. A prepared
  // package by itself does not prove that any client installed it.
  const clientNames = {
    codex: "Codex",
    claude: "Claude Code",
    antigravity: "Antigravity",
    verdent: "Verdent",
  };
  let targets = [],
    target,
    reports = [],
    checking = false,
    problem = "",
    installing = "",
    installedOnly = false;
  async function control(method, input) {
    const response = await host.request({
      audience: "praxis-control",
      path: "/api/code/v1/workspaces/" + method,
      init: {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
        signal: lifetime.signal,
      },
    });
    if (!response.ok) throw Error("无法连接个人容器");
    return response.json();
  }
  async function readClients(ticket) {
    const result = await control("plugins", {
      workspace: target.workspaceId,
      runtime: target.activeRuntimeId,
      ticket,
    });
    if (
      !Array.isArray(result.clients) ||
      !result.clients.length ||
      result.clients.some(
        (c) =>
          !Object.hasOwn(clientNames, c.client) ||
          typeof c.available !== "boolean" ||
          !c.installed ||
          typeof c.installed !== "object",
      )
    )
      throw Error("无法核实客户端安装状态");
    return result.clients.filter((c) => c.available);
  }
  function installedOn(item) {
    return reports.filter(
      (c) =>
        Object.hasOwn(c.installed, item.plugin_key) &&
        /^[a-f0-9]{64}$/.test(c.installed[item.plugin_key]),
    );
  }
  function employeeAction(item) {
    if (!item.package_sha256 || !["skill", "mcp"].includes(item.kind))
      return "";
    const found = installedOn(item);
    if (!found.length) return "安装";
    if (found.some((c) => c.installed[item.plugin_key] !== item.package_sha256))
      return "更新";
    return found.length === reports.length ? "" : "补全安装";
  }
  async function loadEmployee() {
    const current = ++revision;
    closePane();
    reports = [];
    problem = "";
    checking = true;
    content.className = "pg-directory";
    content.replaceChildren(empty("正在获取已授权插件…"));
    try {
      const next = await list("/catalog?approved_only=true");
      if (disposed || current !== revision) return;
      catalog = next.filter((item) => item.status === "approved");
    } catch {
      if (!disposed && current === revision)
        content.replaceChildren(empty("无法加载授权目录，请刷新重试。"));
      return;
    }
    if (!catalog.length) {
      checking = false;
      drawEmployee();
      return;
    }
    drawEmployee();
    try {
      const ready = new Map();
      let cursor = null;
      do {
        const result = await control("command", {
          command: "list",
          params: { cursor, limit: 100 },
        });
        if (disposed || current !== revision) return;
        for (const ws of result.data.items)
          if (
            ws.status === "ready" &&
            ws.activeRuntimeId &&
            !ready.has(ws.activeRuntimeId)
          )
            ready.set(ws.activeRuntimeId, ws);
        cursor = result.data.nextCursor;
      } while (cursor);
      targets = [...ready.values()];
      target = ready.get(target?.activeRuntimeId) || targets[0];
      if (!target) problem = "没有就绪的工作区，当前只能浏览已授权插件。";
      else {
        const clients = await readClients();
        if (disposed || current !== revision) return;
        reports = clients;
        if (!reports.length) problem = "当前容器没有接入可用的客户端。";
      }
    } catch {
      if (disposed || current !== revision) return;
      problem = "当前无法读取容器安装状态，暂时不能安装或更新。";
    }
    checking = false;
    drawEmployee();
  }
  async function installEmployee(item) {
    if (installing || !target || !reports.length || !employeeAction(item))
      return;
    installing = item.plugin_key;
    message("");
    drawEmployee();
    let result = "",
      failed = false;
    try {
      const plan = await send(
        "/packages/" + enc(item.plugin_key) + "/install",
        {
          workspace: target.workspaceId,
          runtime: target.activeRuntimeId,
          package_sha256: item.package_sha256,
        },
      );
      if (disposed) return;
      if (
        plan.plugin_key !== item.plugin_key ||
        plan.package_sha256 !== item.package_sha256 ||
        !/^[a-f0-9]{64}$/.test(plan.ticket)
      )
        throw Error("无法验证安装包");
      reports = await readClients(plan.ticket);
      const done = installedOn(item).filter(
        (c) => c.installed[item.plugin_key] === item.package_sha256,
      );
      failed = !done.length || done.length !== reports.length;
      result = failed
        ? "部分客户端未完成安装，请检查客户端状态。"
        : item.name + " 已安装";
    } catch {
      result = "安装未完成，请刷新检查授权、版本和容器连接。";
      failed = true;
    } finally {
      installing = "";
      if (!disposed) {
        drawEmployee();
        message(result, failed);
      }
    }
  }
  function employeeButton(item) {
    const label = employeeAction(item);
    if (!label) return null;
    const btn = button(
      installing === item.plugin_key ? "安装中…" : label,
      () => installEmployee(item),
      "pg-primary pg-employee-action",
    );
    btn.disabled = !!installing || !reports.length;
    if (btn.disabled) btn.title = problem || "正在核对安装状态";
    return btn;
  }
  function employeeDetails(item) {
    const clients = reports.map((c) =>
      bar(
        el("strong", null, clientNames[c.client]),
        hint(
          !installedOn(item).includes(c)
            ? "未安装"
            : c.installed[item.plugin_key] === item.package_sha256
              ? "已安装"
              : "待更新",
        ),
      ),
    );
    inspect(
      item.plugin_key,
      item.name,
      stack(
        el("p", null, item.description || item.plugin_key),
        facts({
          插件标识: item.plugin_key,
          类型: types[item.kind],
          企业版本: item.active_version || "—",
        }),
        box(
          "pg-divider",
          el("h3", null, "客户端安装状态"),
          !item.package_sha256 || !["skill", "mcp"].includes(item.kind)
            ? hint("该条目没有可安装的 Skill 或 MCP 包。")
            : clients.length
              ? stack(...clients)
              : hint(problem || "正在核对安装状态…"),
        ),
        employeeButton(item),
      ),
    );
    title.prepend(icon(symbolFor(item), 24));
  }
  function employeeCard(item) {
    const found = installedOn(item);
    const action = employeeAction(item);
    const label = found.length
      ? action === "更新"
        ? "待更新"
        : action === "补全安装"
          ? "部分安装"
          : "已安装"
      : "已授权";
    const details = button("查看详情", () => employeeDetails(item));
    details.setAttribute("aria-label", "查看详情 " + item.name);
    return el(
      "article",
      {
        className: "pg-tile",
        "data-record": item.plugin_key,
        onClick: (e) => {
          if (!e.target.closest("button") && !window.getSelection()?.toString())
            employeeDetails(item);
        },
      },
      box(
        "pg-tile-head",
        box("pg-logo", icon(symbolFor(item), 28)),
        box(
          "pg-tile-name",
          el("h3", null, item.name),
          hint(
            [types[item.kind], item.active_version && "v" + item.active_version]
              .filter(Boolean)
              .join(" · "),
          ),
        ),
        el(
          "span",
          {
            className:
              "pg-release-state " +
              (found.length ? (action ? "pending_review" : "approved") : ""),
          },
          label,
        ),
      ),
      el("p", null, item.description || item.plugin_key),
      found.length > 0 &&
        hint(found.map((c) => clientNames[c.client]).join(" · ")),
      box(
        "pg-tile-foot",
        details,
        employeeButton(item) ||
          hint(found.length ? "已是最新版本" : "无安装包"),
      ),
    );
  }
  function drawEmployee() {
    const installed = catalog.filter((item) => installedOn(item).length);
    tabs.replaceChildren(
      ...[
        "已授权 (" + catalog.length + ")",
        "已安装" + (reports.length ? " (" + installed.length + ")" : ""),
      ].map((label, index) => {
        const node = button(label, () => {
          if (installedOnly === !!index) return;
          closePane();
          installedOnly = !!index;
          query = "";
          kind = "";
          page = 1;
          drawEmployee();
        });
        node.setAttribute("role", "tab");
        node.setAttribute("aria-selected", String(installedOnly === !!index));
        return node;
      }),
    );
    content.replaceChildren();
    if (!catalog.length) {
      content.append(
        box(
          "pg-empty pg-stack",
          el("h3", null, "暂无已授权插件"),
          hint("请联系企业管理员发布插件并为你开通使用权限。"),
        ),
      );
      return;
    }
    const input = fieldInput({
      type: "search",
      "aria-label": "搜索插件",
      placeholder: "搜索名称、标识或描述",
      value: query,
      onInput: (e) => {
        query = e.target.value;
        page = 1;
        closePane();
        render();
      },
    });
    const toolbar = box(
      "pg-toolbar",
      box("pg-search", icon("search"), input),
      box(
        "pg-filter",
        select(
          "插件类型",
          { "": "全部类型", ...types },
          (value) => {
            kind = value;
            page = 1;
            closePane();
            render();
          },
          kind,
        ),
      ),
    );
    if (targets.length > 1) {
      const pick = select(
        "安装目标",
        Object.fromEntries(
          targets.map((ws) => [
            ws.activeRuntimeId,
            ws.spec.displayName || ws.workspaceId,
          ]),
        ),
        (id) => {
          target = targets.find((ws) => ws.activeRuntimeId === id);
          page = 1;
          void loadEmployee();
        },
        target?.activeRuntimeId,
      );
      pick.disabled = !!installing || checking;
      toolbar.append(box("pg-filter", pick));
    } else if (target)
      toolbar.append(
        hint("个人容器 · " + (target.spec.displayName || target.workspaceId)),
      );
    content.append(toolbar);
    function render() {
      while (content.lastChild !== toolbar) content.lastChild.remove();
      if (checking || problem) {
        content.append(
          box("pg-connection", checking ? "正在核对容器安装状态…" : problem),
        );
        if (installedOnly) return;
      }
      const term = query.trim().toLowerCase();
      const matches = (installedOnly ? installed : catalog).filter(
        (item) =>
          (!kind || kind === item.kind) &&
          [item.name, item.plugin_key, item.description]
            .join(" ")
            .toLowerCase()
            .includes(term),
      );
      page = Math.min(page, Math.max(1, Math.ceil(matches.length / limit)));
      if (!matches.length) {
        content.append(
          empty(
            term || kind ? "没有匹配的插件" : "当前容器没有已安装的授权插件。",
          ),
        );
        return;
      }
      const grid = box(
        "pg-catalog",
        ...matches.slice((page - 1) * limit, page * limit).map(employeeCard),
      );
      grid.setAttribute("data-praxis-records", "");
      content.append(grid);
      pager(matches.length);
      if (selection) {
        const selected = matches.find((i) => i.plugin_key === selection);
        if (selected) employeeDetails(selected);
        else closePane();
      }
    }
    render();
  }
  async function refresh() {
    if (employee) {
      if (!installing) await loadEmployee();
      return;
    }
    const current = ++revision;
    try {
      if (tab === "audit") {
        const data = await get(
          "/audit?page=" +
            page +
            "&page_size=" +
            limit +
            (auditKey ? "&target_key=" + enc(auditKey) : ""),
        );
        if (current !== revision || disposed) return;
        audit = data.items || [];
        auditTotal = data.total || 0;
      } else {
        const result = await Promise.all([
          list("/catalog"),
          list("/packages/versions"),
          list("/requests?status=pending"),
          get("/authorization/rules"),
        ]);
        if (current !== revision || disposed) return;
        [catalog, versions, requests] = result;
        rules = result[3].items || [];
      }
      const selected = selection;
      const section = paneBody.querySelector("[aria-pressed=true]")?.dataset
        .section;
      draw();
      if (selected) {
        const match = Array.from(
          content.querySelectorAll("[data-record]"),
        ).find((n) => n.dataset.record === selected);
        if (tab === "list" && match)
          manage(
            catalog.find((i) => i.plugin_key === selected),
            section,
          );
        else if (match) recordDetails.get(match)?.();
        else closePane();
      }
    } catch (e) {
      if (!disposed && revision === current) {
        closePane();
        message(e.message, true);
        content.replaceChildren(empty("加载失败"), button("重试", refresh));
      }
    }
  }
  function icon(name, size = 16) {
    return el("img", {
      className: "pg-icon",
      src: icons[name],
      alt: "",
      width: size,
      height: size,
    });
  }
  function command(name, label, handler, variant = "") {
    const node = button(label, handler, "pg-command " + variant);
    node.prepend(icon(name));
    return node;
  }
  tabs.addEventListener("keydown", (e) => {
    const buttons = Array.from(tabs.children);
    const index = buttons.indexOf(e.target);
    const next = {
      ArrowRight: (index + 1) % buttons.length,
      ArrowLeft: (index + buttons.length - 1) % buttons.length,
      Home: 0,
      End: buttons.length - 1,
    }[e.key];
    if (typeof next !== "number") return;
    e.preventDefault();
    buttons[next].focus();
    buttons[next].click();
  });
  function switchTab(key) {
    if (key === tab && tabs.childElementCount) return;
    closePane();
    tab = key;
    page = 1;
    message("");
    content.replaceChildren(empty("加载中…"));
    void refresh();
  }
  function draw() {
    if (employee) return drawEmployee();
    const pending = versions.filter(isPending);
    const refocus =
      tabs.contains(document.activeElement) &&
      document.activeElement.matches(":focus-visible");
    tabs.replaceChildren(
      ...Object.entries({
        list: "插件列表",
        pending: "待审批 (" + (requests.length + pending.length) + ")",
        audit: "操作记录",
      }).map(([key, label]) => {
        const node = button(label, () => switchTab(key));
        node.setAttribute("role", "tab");
        node.setAttribute("aria-selected", String(key === tab));
        node.tabIndex = key === tab ? 0 : -1;
        return node;
      }),
    );
    if (refocus) tabs.querySelector('[aria-selected="true"]')?.focus();
    content.className = tab === "list" ? "pg-directory" : "pg-card";
    content.replaceChildren();
    if (tab === "list") {
      const search = fieldInput({
        type: "search",
        "aria-label": "搜索插件",
        placeholder: "搜索名称、标识或描述",
        value: query,
        onInput: (e) => {
          closePane();
          query = e.target.value;
          page = 1;
          drawList();
        },
      });
      content.append(
        box(
          "pg-toolbar",
          box("pg-search", icon("search"), search),
          box(
            "pg-filter",
            select(
              "插件类型",
              { "": "全部类型", ...types },
              (v) => {
                closePane();
                kind = v;
                page = 1;
                drawList();
              },
              kind,
            ),
          ),
          box(
            "pg-filter",
            select(
              "插件状态",
              {
                "": "全部状态",
                approved: t.approved,
                missing: "缺少安装包",
                unassigned: "未设置使用权限",
                blocked: t.blocked,
                pending_review: t.pending,
              },
              (v) => {
                closePane();
                status = v;
                page = 1;
                drawList();
              },
              status,
            ),
          ),
          command("plus", "添加插件", () => add(), "pg-primary"),
        ),
      );
      drawList();
    } else if (tab === "pending") {
      drawApprovals(pending);
    } else {
      drawAudit();
    }
  }
  function facts(entries) {
    return el(
      "dl",
      { className: "pg-facts" },
      ...Object.entries(entries).flatMap(([key, value]) => [
        el("dt", null, key),
        el("dd", null, value || "—"),
      ]),
    );
  }
  function drawAudit() {
    const labels = {
      "policy.updated": "更新接入策略",
      "catalog.upsert": "更新插件",
      "catalog.deleted": "删除插件",
      "request.submitted": "提交接入申请",
      "request.approved": "批准接入",
      "request.rejected": "驳回接入",
      "auth_rule.upsert": "更新授权",
      "auth_rule.deleted": "移除授权",
      "workflow.draft_saved": "保存审批草稿",
      "workflow.published": "发布审批流程",
      "workflow.notification.sent": "发送审批通知",
      "web_tools.config_updated": "更新联网工具",
      "tenant.initialized": "初始化企业",
      "package.installed": "安装插件",
      "package.rejected": "驳回版本",
      "package.uploaded": "上传版本",
      "package.analyzed": "分析版本",
      "package.published": "发布版本",
      "package.revoked": "停用版本",
    };
    const filter = fieldInput({
      type: "search",
      "aria-label": "操作对象",
      placeholder: "按完整对象标识筛选",
      value: auditKey,
    });
    function apply(value) {
      closePane();
      auditKey = value;
      page = 1;
      void refresh();
    }
    filter.onkeydown = (e) => {
      if (e.key === "Enter") apply(filter.value.trim());
    };
    filter.oninput = () => {
      if (!filter.value && auditKey) apply("");
    };
    content.append(
      box(
        "pg-toolbar pg-review-toolbar",
        box("pg-search", icon("search"), filter),
        button("查询", () => apply(filter.value.trim())),
        auditKey && button("重置", () => apply(""), "pg-link"),
        hint("共 " + auditTotal + " 条记录"),
      ),
    );
    if (!audit.length) {
      content.append(empty(t.emptyAudit));
      return;
    }
    const openAudit = [];
    const rows = audit.map((e) => {
      const time = new Date(e.created_at).toLocaleString(host.locale, {
        hour12: false,
      });
      const action = labels[e.action] || e.action;
      const result =
        { succeeded: "成功", failed: "失败", denied: "拒绝" }[e.outcome] ||
        e.outcome ||
        "—";
      const open = () =>
        inspect(
          e.id,
          "操作详情",
          bar(el("h3", null, action), hint(result)),
          facts({
            操作时间: time,
            操作人: e.actor,
            调用服务: e.actor_service,
            操作对象: e.target_key,
            目标版本: e.target_version,
            操作标识: e.action,
            请求编号: e.request_id,
          }),
          el("h3", null, "操作内容"),
          el("pre", null, e.detail || "—"),
        );
      openAudit.push(open);
      return [
        time,
        el("strong", null, action),
        e.target_key,
        e.actor,
        result,
        button("详情", open, "pg-link"),
      ];
    });
    const region = table(
      ["操作时间", "操作类型", "对象", "操作人", "结果", "操作"],
      rows,
      "pg-audit-table",
    );
    region.querySelectorAll("tbody tr").forEach((tr, i) => {
      tr.dataset.record = audit[i].id;
      recordDetails.set(tr, openAudit[i]);
      tr.onclick = (e) => {
        if (!e.target.closest("button") && !window.getSelection()?.toString())
          openAudit[i]();
      };
    });
    content.append(region);
    pager(auditTotal);
  }
  function drawApprovals(pending) {
    const entries = [
      ...pending.map((v) => ({
        item: v,
        type: "版本发布",
        assessment: packageAssessment(v),
      })),
      ...requests.map((req) => ({
        item: req,
        type: "接入申请",
        assessment: { state: "待审批" },
      })),
    ].sort((a, b) => (b.item.created_at || 0) - (a.item.created_at || 0));
    const count = hint("");
    const search = fieldInput({
      type: "search",
      "aria-label": "搜索审批",
      placeholder: "搜索插件名称、标识或版本",
      value: approvalQuery,
      onInput: (e) => {
        closePane();
        approvalQuery = e.target.value;
        page = 1;
        update();
      },
    });
    const options = { "": "全部状态" };
    for (const { assessment } of entries)
      options[assessment.state] = assessment.state;
    if (!Object.hasOwn(options, approvalState)) approvalState = "";
    const toolbar = box(
      "pg-toolbar pg-review-toolbar",
      box("pg-search", icon("search"), search),
      box(
        "pg-filter",
        select(
          "审批状态",
          options,
          (value) => {
            closePane();
            approvalState = value;
            page = 1;
            update();
          },
          approvalState,
        ),
      ),
      count,
    );
    content.append(toolbar);
    function update() {
      while (content.lastChild !== toolbar) content.lastChild.remove();
      const term = approvalQuery.trim().toLowerCase();
      const matches = entries.filter(
        ({ item, assessment }) =>
          (!approvalState || approvalState === assessment.state) &&
          [item.name, item.manifest?.name, item.plugin_key, item.version]
            .join(" ")
            .toLowerCase()
            .includes(term),
      );
      count.textContent = "显示 " + matches.length + " 条记录";
      page = Math.min(page, Math.max(1, Math.ceil(matches.length / limit)));
      if (!matches.length) {
        content.append(
          empty(entries.length ? "没有匹配的审批记录" : t.emptyRequests),
        );
        return;
      }
      const rows = matches.slice((page - 1) * limit, page * limit);
      const region = table(
        ["插件名称", "类型", "审批事项", "版本", "提交时间", "状态", "操作"],
        rows.map(approvalCells),
        "pg-review-table",
      );
      region.setAttribute("data-praxis-records", "");
      region.querySelectorAll("tbody tr").forEach((tr, index) => {
        tr.dataset.record = rows[index].item.id;
        recordDetails.set(tr, () => openApproval(rows[index]));
        tr.addEventListener("click", (event) => {
          if (
            !event.target.closest("button") &&
            !window.getSelection()?.toString()
          )
            openApproval(rows[index]);
        });
      });
      content.append(region);
      pager(matches.length);
    }
    update();
  }

  function openApproval({ item, type }) {
    if (type === "接入申请") {
      inspect(item.id, "接入审批", requestRow(item));
      return;
    }
    const detail = versionRow(item);
    const report = detail.querySelector(".pg-report");
    if (report) report.open = true;
    inspect(item.id, "版本审批", detail);
  }

  function approvalCells(entry) {
    const { item, type, assessment } = entry;
    const state = assessment.state;
    const tone =
      assessment.blocked || assessment.failed
        ? "error"
        : assessment.ready || type === "接入申请"
          ? "review"
          : "waiting";
    const name = item.name || item.manifest?.name || item.plugin_key;
    const title = el("strong", { title: name }, name);
    const actions = row();
    if (item.status === "pending_analysis" || assessment.failed) {
      actions.append(
        task(
          assessment.failed ? "重新分析" : "执行安全分析",
          () => analyze(item.id),
          "pg-link",
        ),
      );
    }
    const action =
      type === "接入申请" ||
      (assessment.ready &&
        !(item.uploaded_by && item.uploaded_by === host.userId))
        ? "审批"
        : assessment.blocked
          ? "查看报告"
          : "详情";
    actions.append(button(action, () => openApproval(entry), "pg-link"));
    return [
      title,
      types[item.kind] || item.kind,
      type,
      item.version || "—",
      item.created_at
        ? new Date(item.created_at).toLocaleString(host.locale, {
            hour12: false,
          })
        : "—",
      el("span", { className: "pg-release-state " + tone }, state),
      actions,
    ];
  }

  function pager(total) {
    if (total <= 10 || (total <= 20 && limit === 20)) return;
    const pages = Math.max(1, Math.ceil(total / limit));
    const move = (n) => {
      closePane();
      page = n;
      if (tab === "audit") void refresh();
      else draw();
    };
    content.append(
      box(
        "pg-pad pg-bar",
        row(
          "共 " + total + " 条",
          select(
            t.rowsPerPage,
            Object.fromEntries(
              PAGE_SIZE_OPTIONS.map((n) => [n, n + " 条 / 页"]),
            ),
            (v) => {
              limit = Number(v);
              move(1);
            },
            String(limit),
          ),
        ),
        row(
          el(
            "button",
            { disabled: page <= 1, onClick: () => move(page - 1) },
            t.previous,
          ),
          t.pageNumber(page, pages),
          el(
            "button",
            { disabled: page >= pages, onClick: () => move(page + 1) },
            t.next,
          ),
        ),
      ),
    );
  }
  function table(headers, rows, cls = "") {
    return box(
      "pg-list " + cls,
      el(
        "table",
        null,
        el(
          "thead",
          null,
          el("tr", null, ...headers.map((h) => el("th", null, h))),
        ),
        el(
          "tbody",
          null,
          ...rows.map((cells) =>
            el(
              "tr",
              null,
              ...cells.map((cell, i) =>
                el("td", { "data-label": i ? headers[i] : "" }, cell ?? "—"),
              ),
            ),
          ),
        ),
      ),
    );
  }
  function drawList() {
    while (content.childElementCount > 1) content.lastChild.remove();
    const matches = catalog.filter(
      (item) =>
        (!kind || kind === item.kind) &&
        (!status ||
          (status === "missing"
            ? missingPackage(item)
            : status === "unassigned"
              ? !permissionScope(item)
              : status === item.status)) &&
        [item.name, item.plugin_key, item.description]
          .join(" ")
          .toLowerCase()
          .includes(query.trim().toLowerCase()),
    );
    page = Math.min(page, Math.max(1, Math.ceil(matches.length / limit)));
    content.append(
      !matches.length
        ? empty(t.emptyCatalog)
        : box(
            "pg-catalog",
            ...matches.slice((page - 1) * limit, page * limit).map(pluginCard),
          ),
    );
    content
      .querySelector(".pg-catalog")
      ?.setAttribute("data-praxis-records", "");
    pager(matches.length);
  }
  function symbolFor(item) {
    return Object.hasOwn(icons, item.plugin_key)
      ? item.plugin_key
      : Object.hasOwn(icons, item.kind)
        ? item.kind
        : "plugin_bundle";
  }
  function stateFor(item) {
    return (
      { approved: t.approved, blocked: t.blocked, pending_review: t.pending }[
        item.status
      ] || item.status
    );
  }
  function missingPackage(item) {
    return item.kind !== "saas" && !item.package_sha256;
  }
  function permissionScope(item) {
    const active = rules.filter(
      (r) => r.plugin_key === item.plugin_key && r.status === "active",
    );
    if (!active.length && item.allowed_roles?.length) return "指定角色";
    const grants = active.filter(
      (r) =>
        r.effect === "allow" &&
        (!r.actions?.length ||
          r.actions.includes("*") ||
          r.actions.includes("use")),
    );
    return [...new Set(grants.map((r) => scopes[r.scope_type]))].join("、");
  }
  function pluginCard(item) {
    const scope = permissionScope(item) || "未授权";
    const symbol = symbolFor(item);
    const state = stateFor(item);
    const permissions = button(
      scope === "未授权" ? "设置使用权限" : scope,
      () => manage(item, "rules"),
    );
    permissions.prepend(icon("people"));
    permissions.setAttribute(
      "aria-label",
      item.name + " · 使用权限 · " + scope,
    );
    const detail = button("管理", () => manage(item));
    detail.append(icon("next"));
    detail.setAttribute("aria-label", "管理 " + item.name);
    return el(
      "article",
      {
        className: "pg-tile",
        "data-record": item.plugin_key,
        "aria-label": item.name,
        onClick: (e) => {
          if (!e.target.closest("button") && !window.getSelection()?.toString())
            manage(item);
        },
      },
      box(
        "pg-tile-head",
        box("pg-logo", icon(symbol, 28)),
        box(
          "pg-tile-name",
          el("h3", { title: item.plugin_key }, item.name),
          hint(
            [
              types[item.kind] || item.kind,
              missingPackage(item)
                ? "缺少安装包"
                : item.active_version && "v" + item.active_version,
            ]
              .filter(Boolean)
              .join(" · "),
          ),
        ),
        el("span", { className: "pg-release-state " + item.status }, state),
      ),
      el("p", null, item.description || item.plugin_key),
      box("pg-tile-foot", permissions, detail),
    );
  }
  function stackName(item) {
    return el(
      "div",
      null,
      el("strong", null, item.name),
      el("div", null, hint(item.plugin_key)),
    );
  }
  function choices(scope, onPick) {
    const node = el("praxis-choice");
    const load = host.choices?.[sources[scope]];
    if (!load) return hint("当前账号无法读取" + scopes[scope] + "目录。");
    node.config = {
      label: scopes[scope],
      value: "",
      load,
      onPick,
      placeholder: "选择" + scopes[scope],
    };
    return node;
  }
  function manage(item, section = "details") {
    const key = item.plugin_key;
    const history = versions.filter((v) => v.plugin_key === key);
    const nav = box(
      "pg-tabs",
      ...Object.entries({
        details: "基本信息",
        rules: "使用权限",
        ...(item.kind !== "saas" && { versions: "版本管理" }),
        preview: t.previewBtn,
      }).map(([id, label]) =>
        el(
          "button",
          {
            "data-section": id,
            "aria-pressed": String(section === id),
            onClick: () => {
              if (id !== section) manage(item, id);
            },
          },
          label,
        ),
      ),
    );
    const area = stack();
    const source =
      {
        builtin: "内置插件",
        enterprise_upload: "企业上传",
        request_approved: "接入申请",
      }[item.source_type] || item.source_type;
    const version = missingPackage(item)
      ? "暂无安装包"
      : item.active_version
        ? "v" + item.active_version
        : "未指定版本";
    const state = el(
      "span",
      { className: "pg-release-state " + item.status },
      stateFor(item),
    );
    inspect(key, item.name, nav, area);
    title.prepend(icon(symbolFor(item), 24));
    area.classList.add("pg-" + section);
    const uploadVersion = () =>
      command(
        "plus",
        "添加版本",
        () => add(item.kind === "mcp" ? "mcp" : "zip", item),
        "pg-primary",
      );
    if (section === "versions") {
      area.append(
        bar(
          stack(el("h3", null, "当前版本 · " + version), hint(source)),
          state,
        ),
        box("pg-divider", bar(el("h3", null, "版本记录"), uploadVersion())),
        hint("新增版本通过审批后发布。"),
      );
      if (!history.length) area.append(empty("暂无上传记录"));
      for (const version of history)
        area.append(box("pg-block", versionRow(version)));
      if (
        history.some((v) => v.status === "published") &&
        item.status === "approved"
      )
        area.append(
          task(
            "紧急停用当前版本",
            async () => {
              const reason = await confirmAction("将停止企业内所有人使用当前版本。请填写原因。", true);
              if (!reason) return;
              await send("/packages/" + enc(key) + "/revoke", { reason });
              closePane();
              await refresh();
            },
            "pg-danger",
          ),
        );
      return;
    }
    if (section === "preview") {
      preview(area, key);
      return;
    }
    if (section === "details") {
      area.append(
        bar(el("h3", null, types[item.kind] || item.kind), state),
        el("p", null, item.description || "暂无描述"),
        facts({ 插件标识: key, 来源: source, 当前版本: version }),
        ...(missingPackage(item)
          ? [bar(hint("请添加安装包并提交审批。"), uploadVersion())]
          : []),
        bar(
          hint("使用范围 · " + (permissionScope(item) || "未授权")),
          button("设置使用权限", () => manage(item, "rules")),
        ),
        box(
          "pg-divider",
          el("h3", null, "允许的工具"),
          toolList(item.allowed_tools),
        ),
      );
      if (item.denied_tools?.length)
        area.append(
          stack(el("h3", null, "禁止的工具"), toolList(item.denied_tools)),
        );
      function toolList(tools) {
        return tools?.length
          ? box("pg-tools", ...tools.map((v) => el("code", null, v)))
          : hint("未指定工具");
      }
      if (["approved", "blocked"].includes(item.status))
        area.append(
          box(
            "pg-divider pg-bar",
            hint(
              item.status === "approved"
                ? "禁用后，所有员工将无法使用此插件。"
                : "重新启用后按原有权限使用。",
            ),
            task(
              item.status === "approved" ? t.block : "重新启用",
              async () => {
                const disable = item.status === "approved";
                if (
                  !await confirmAction(
                    (disable ? "确认禁用" : "确认重新启用") + item.name + "？",
                  )
                )
                  return;
                await send(
                  "/catalog/" + enc(key),
                  { ...item, status: disable ? "blocked" : "approved" },
                  "PUT",
                );
                closePane();
                await refresh();
              },
              item.status === "approved" ? "pg-danger" : "",
            ),
          ),
        );
      return;
    }
    const existing = rules.filter((r) => r.plugin_key === key);
    const addTarget = stack();
    let scopeId = "";
    const sub = fieldInput({ type: "checkbox" });
    const effect = select("规则效果", { allow: "允许", deny: "拒绝" });
    function changeScope(v) {
      scopeId = "";
      sub.checked = false;
      addTarget.replaceChildren();
      if (v !== "all") addTarget.append(choices(v, (id) => (scopeId = id)));
      if (v === "organization")
        addTarget.append(el("label", null, sub, " 包含下级部门"));
    }
    const scope = select("授权对象", scopes, changeScope);
    changeScope(scope.value);
    const flags = Object.entries(actions).map(([value, label]) =>
      el(
        "label",
        null,
        fieldInput({ type: "checkbox", value, checked: value === "use" }),
        " " + label,
      ),
    );
    area.append(
      el("h3", null, t.addRule),
      box("pg-columns", field("授权对象", scope), field("规则效果", effect)),
      addTarget,
      box("pg-checks", ...flags),
      task("保存授权", async () => {
        const selected = flags
          .map((f) => f.firstChild)
          .filter((x) => x.checked)
          .map((x) => x.value);
        if (scope.value !== "all" && !scopeId)
          throw Error("请先选择" + scopes[scope.value]);
        if (!selected.length) throw Error("请至少选择一种权限");
        if (scope.value === "all" && !await confirmAction("确认将此规则应用到全体员工？"))
          return;
        await send(
          "/authorization/rules",
          {
            plugin_key: key,
            effect: effect.value,
            scope_type: scope.value,
            scope_id: scopeId,
            include_sub_orgs: sub.checked,
            actions: selected,
          },
          "PUT",
        );
        await refresh();
      }),
      box("pg-divider", el("h3", null, "当前规则（" + existing.length + "）")),
      hint("拒绝规则优先。可通过权限预览核对具体员工的访问权限。"),
    );
    if (item.allowed_roles?.length)
      area.append(hint("插件允许角色 · " + item.allowed_roles.join("、")));
    if (!existing.length) area.append(empty("暂无自定义规则"));
    const labels = new Map();
    for (const r of existing) {
      const name = el(
        "strong",
        null,
        scopes[r.scope_type] + " " + (r.scope_id || ""),
      );
      if (r.scope_id && host.choices?.[sources[r.scope_type]]) {
        const source = host.choices[sources[r.scope_type]];
        if (!labels.has(source)) labels.set(source, source(lifetime.signal));
        labels
          .get(source)
          .then((options) => {
            const match = options.find((o) => o.value === r.scope_id);
            if (match)
              name.textContent = scopes[r.scope_type] + " · " + match.label;
          })
          .catch(() => {});
      }
      area.append(
        bar(
          el(
            "div",
            null,
            name,
            r.include_sub_orgs ? "（含下级部门）" : "",
            el(
              "div",
              null,
              hint(
                (r.effect === "allow" ? "允许" : "拒绝") +
                  " · " +
                  r.actions.map((a) => actions[a]).join("、"),
              ),
            ),
          ),
          task(
            t.deleteRule,
            async () => {
              if (!await confirmAction("确认移除 " + name.textContent + " 的规则？"))
                return;
              await send(
                "/authorization/rules/" + enc(r.id),
                undefined,
                "DELETE",
              );
              await refresh();
            },
            "pg-danger",
          ),
        ),
      );
    }
  }
  function preview(area, key) {
    let user = "",
      org = "",
      role = "";
    const result = el("div", { role: "status", className: "pg-result" });
    let generation = 0;
    const clear = () => {
      generation++;
      result.replaceChildren();
    };
    area.oninput = clear;
    area.onchange = clear;
    const action = select("操作", actions),
      tool = fieldInput({ placeholder: "工具名（可选）" });
    area.append(
      el("h3", null, "选择员工"),
      choices("user", (v) => {
        clear();
        user = v;
      }),
      box("pg-columns", field("检查操作", action), field("工具名称", tool)),
      box(
        "pg-divider",
        el("h3", null, "模拟身份（可选）"),
        hint("身份目录不可用时，按以下部门和角色模拟。"),
      ),
      box(
        "pg-columns",
        box(
          "pg-field",
          "部门",
          choices("organization", (v) => {
            clear();
            org = v;
          }),
        ),
        box(
          "pg-field",
          "角色",
          choices("role", (v) => {
            clear();
            role = v;
          }),
        ),
      ),
      task("检查权限", async () => {
        clear();
        const current = generation;
        if (!user) throw Error("请选择员工");
        const data = await send("/authorization/preview", {
          plugin_key: key,
          user_id: user,
          org_ids: org ? [org] : [],
          roles: role ? [role] : [],
          action: action.value,
          tool_name: tool.value.trim(),
        });
        if (current !== generation) return;
        result.dataset.allowed = String(data.allowed);
        result.append(
          el("strong", null, data.allowed ? "允许" : "拒绝"),
          el(
            "div",
            null,
            hint(
              {
                default_deny_no_matching_allow_rule: "没有匹配的使用授权",
                explicit_deny_rule_matched: "已命中拒绝规则",
                allow_rule_matched: "已命中允许规则",
                approved_legacy_role_matched: "员工角色在插件允许范围内",
                tool_explicitly_denied_in_catalog: "插件已禁用该工具",
                tool_not_in_catalog_allowlist: "工具未列入允许范围",
                plugin_status_blocked: "插件已禁用",
                plugin_status_pending_review: "插件尚未发布",
              }[data.reason] || data.reason,
            ),
          ),
        );
      }),
      result,
    );
  }
  function requestRow(req) {
    return stack(bar(stackName(req),hint("接入申请 · "+req.requested_by)),el("p",null,req.justification),hint((req.requested_capabilities||[]).join("、")),el("a",{href:"#company/approvals"},"前往审批中心"));
  }
  function versionRow(v) {
    const a = packageAssessment(v);
    const buttons = row();
    if (v.status === "pending_analysis" || a.failed)
      buttons.append(
        task(a.failed ? "重新分析" : "执行安全分析", () => analyze(v.id)),
      );
    if(v.status==="analyzed") buttons.append(el("a",{href:"#company/approvals"},"前往审批中心"));
    return stack(
      bar(
        el("strong", null, v.plugin_key + " · v" + v.version),
        hint((types[v.kind] || v.kind) + " · " + a.state),
      ),
      v.manifest?.import &&
        el(
          "details",
          null,
          el("summary", null, "来源与运行配置"),
          el("pre", null, JSON.stringify(v.manifest.import, null, 2)),
        ),
      v.status === "pending_analysis"
        ? hint("安全分析完成后可查看风险报告。")
        : packageReport(v),
      v.review_note && hint(v.review_note),
      buttons,
    );
  }
  async function analyze(id) {
    message("正在进行安全分析…");
    try {
      const data = await send("/packages/" + enc(id) + "/analyze");
      message(
        packageAssessment(data).ready
          ? "分析完成，等待审批。"
          : "分析完成，请查看安全报告。",
      );
    } catch (e) {
      message("版本已保存。" + e.message, true);
    } finally {
      await refresh();
    }
  }
  function add(initial = "market", target) {
    const expected = target?.plugin_key;
    const uploadPath =
      "/packages/upload" + (expected ? "?target=" + enc(expected) : "");
    const form = stack();
    form.classList.add("pg-import");
    const labels = {
      ...(!expected && { market: "内置市场" }),
      ...(target?.kind !== "plugin_bundle" && { git: "GitHub" }),
      ...((!target || target.kind === "mcp") && { mcp: "MCP 服务" }),
      ...(target?.kind !== "mcp" && { zip: "上传 ZIP" }),
    };
    const tabs = box("pg-tabs");
    panel(expected ? "添加版本 · " + expected : "添加插件", tabs, form);
    async function upload(value, zip = false) {
      if (expected && !zip && expected !== value.plugin_key)
        throw Error("插件标识与当前插件不一致，请从添加插件入口导入。");
      const data = zip
        ? await apiRequest(
            host,
            base +
              uploadPath +
              (expected ? "&kind=" : "?kind=") +
              value.kind +
              "&update_policy=" +
              value.policy,
            {
              method: "POST",
              headers: { "Content-Type": "application/zip" },
              body: await value.file.arrayBuffer(),
            },
          )
        : await send(uploadPath, value);
      if (!data.id) throw Error("版本未保存");
      dialog.close();
      closePane();
      approvalQuery = "";
      approvalState = "";
      tab = "pending";
      page = 1;
      content.replaceChildren(empty("正在分析新版本…"));
      await analyze(data.id);
    }
    function choose(source) {
      tabs.replaceChildren(
        ...Object.entries(labels).map(([key, label]) =>
          el(
            "button",
            {
              "aria-pressed": String(source === key),
              onClick: () => choose(key),
            },
            label,
          ),
        ),
      );
      tabs.hidden = Object.keys(labels).length === 1;
      form.dataset.source = source;
      form.replaceChildren();
      feedback.hidden = true;
      const version = fieldInput({
        value: expected ? "" : "1.0.0",
        placeholder: "例如 1.1.0",
      });
      if (source === "market") {
        for (const [key, name, desc] of [
          ["decision-notes", "决策纪要", "从会议记录中提取决定和后续任务。"],
          ["release-summary", "发布说明", "将变更记录整理成发布说明。"],
        ]) {
          form.append(
            bar(
              row(
                box("pg-logo", icon("skill", 23)),
                el(
                  "div",
                  null,
                  el("strong", null, name),
                  el("div", null, hint(desc)),
                ),
              ),
              task(
                "导入" + name,
                () =>
                  upload({
                    kind: "skill",
                    plugin_key: key,
                    market: key,
                    version: "1.0.0",
                  }),
                "",
              ),
            ),
          );
        }
      } else if (source === "zip") {
        const file = fieldInput({ type: "file", accept: ".zip" });
        const type = select("文件类型", {
          skill: "独立 Skill（SKILL.md）",
          plugin_bundle: "插件包（plugin.json）",
        });
        const policy = select("更新方式", {
          notify: "提醒更新",
          force: "强制更新",
        });
        form.append(
          target
            ? field("更新方式", policy)
            : box(
                "pg-columns",
                field("文件类型", type),
                field("更新方式", policy),
              ),
          ...(target
            ? [hint(types[target.kind] + " · 包内插件标识必须为 " + expected)]
            : []),
          field("ZIP 文件", file),
          task("上传并分析", () => {
            if (!file.files[0]) {
              file.setAttribute("aria-invalid", "true");
              throw Error("请选择 ZIP 文件");
            }
            file.removeAttribute("aria-invalid");
            return upload(
              {
                file: file.files[0],
                kind: target?.kind || type.value,
                policy: policy.value,
              },
              true,
            );
          }),
        );
      } else if (source === "git") {
        const url = fieldInput({
            placeholder: "https://github.com/owner/repository",
          }),
          ref = fieldInput({ value: "HEAD" }),
          type = select("仓库内容", {
            skill: "Skill · SKILL.md",
            mcp: "MCP · mcp.json",
          });
        url.addEventListener("input", () => url.removeAttribute("aria-invalid"));
        version.addEventListener("input", () => version.removeAttribute("aria-invalid"));
        form.append(
          field("公开 GitHub 仓库", url),
          ...(!target ? [field("根目录内容", type)] : []),
          box(
            "pg-columns",
            field("分支、标签或提交", ref),
            field("版本", version),
          ),
          task("导入并分析", () => {
            url.removeAttribute("aria-invalid");
            version.removeAttribute("aria-invalid");
            let repo;
            try {
              repo = new URL(url.value.trim());
            } catch {
              url.setAttribute("aria-invalid", "true");
              throw Error("请输入以 https:// 开头的公开 GitHub 仓库地址。");
            }
            if (repo.protocol !== "https:") {
              url.setAttribute("aria-invalid", "true");
              throw Error("仅支持 https:// 开头的公开 GitHub 仓库地址。");
            }
            if (!version.value.trim()) {
              version.setAttribute("aria-invalid", "true");
              throw Error("请填写版本号，例如 1.0.0。");
            }
            return upload({
              plugin_key:
                expected ||
                repo.pathname
                  .split("/")
                  .filter(Boolean)
                  .at(-1)
                  ?.replace(/\.git$/, ""),
              version: version.value.trim(),
              source_url: repo.href,
              ref: ref.value.trim(),
              kind: target?.kind || type.value,
            });
          }),
        );
      } else {
        const input = fieldInput({ multiline: true,
          rows: 9,
          "aria-label": "MCP JSON",
          placeholder:
            '{"mcpServers":{"docs":{"url":"https://docs.example.org/mcp"}}}',
        });
        input.addEventListener("input", () => input.removeAttribute("aria-invalid"));
        version.addEventListener("input", () => version.removeAttribute("aria-invalid"));
        form.append(
          field("版本", version),
          field("单个 MCP 服务配置", input),
          hint("请求头和环境变量仅填写 secret:// 引用，请勿粘贴凭据。"),
          task("导入并分析", () => {
            input.removeAttribute("aria-invalid");
            version.removeAttribute("aria-invalid");
            if (!version.value.trim()) {
              version.setAttribute("aria-invalid", "true");
              throw Error("请填写版本号，例如 1.0.0。");
            }
            let parsed;
            try {
              parsed = JSON.parse(input.value);
            } catch {
              input.setAttribute("aria-invalid", "true");
              throw Error("请检查 JSON 格式");
            }
            const entries = Object.entries(parsed?.mcpServers ?? parsed ?? {});
            if (entries.length !== 1) {
              input.setAttribute("aria-invalid", "true");
              throw Error("请一次导入一个 MCP 服务");
            }
            const [key, mcp] = entries[0];
            return upload({
              plugin_key: key,
              version: version.value.trim(),
              kind: "mcp",
              mcp,
            });
          }),
        );
      }
      const note = hint("导入后自动分析安全风险，审批通过后发布。");
      if (source === "market") form.append(note);
      else form.append(box("pg-divider pg-bar", note, form.lastChild));
    }
    choose(initial);
  }
  async function settings(activeTab = "policy") {
    const card = stack();
    const nav = box(
      "pg-tabs",
      ...Object.entries({
        policy: t.policyBtn,
        workflows: t.tabWorkflows,
        webtools: t.tabWebTools,
      }).map(([key, label]) =>
        el(
          "button",
          {
            "aria-pressed": String(activeTab === key),
            onClick: () => settings(key),
          },
          label,
        ),
      ),
    );
    panel("管理设置", nav, card);
    card.classList.add("pg-settings");
    try {
      if (activeTab === "policy") {
        const draft = await get("/policy");
        card.append(el("h3", null, "插件接入与授权"));
        for (const [key, label] of Object.entries({
          strict_allowlist: t.strictLabel,
          allow_member_custom_mcp: t.customMCPLabel,
          require_oauth_for_saas: t.oauthLabel,
        })) {
          card.append(
            el(
              "label",
              null,
              fieldInput({
                type: "checkbox",
                checked: draft[key],
                onChange: (e) => (draft[key] = e.target.checked),
              }),
              " " + label,
            ),
          );
        }
        card.append(
          task(t.savePolicy, async () => {
            await send("/policy", draft, "PUT");
            message("接入策略已保存");
          }),
        );
      } else if (activeTab === "webtools") {
        // W01: Managed Enterprise Web Tools (web_search & web_fetch)
        const wt = await apiRequest(
          host,
          "/api/plugins-management/v1/web-tools",
        );
        let draft = {
          ...wt,
          allowed_domains: wt.allowed_domains || [],
          blocked_domains: wt.blocked_domains || [],
        };
        function setting(key, label, list = false) {
          return field(
            label,
            fieldInput({
              value: list
                ? draft[key].join(", ")
                : draft[key] || (key === "provider" ? "tavily" : ""),
              onInput: (e) => {
                draft[key] = list
                  ? e.target.value
                      .split(",")
                      .map((x) => x.trim())
                      .filter(Boolean)
                  : e.target.value;
              },
            }),
          );
        }
        card.append(
          el("h3", null, "联网能力"),
          box(
            "pg-checks",
            ...[
              ["search_enabled", "联网搜索"],
              ["fetch_enabled", "抓取网页正文"],
            ].map(([key, label]) =>
              el(
                "label",
                null,
                fieldInput({
                  type: "checkbox",
                  checked: draft[key],
                  onChange: (e) => (draft[key] = e.target.checked),
                }),
                label,
              ),
            ),
          ),
          box(
            "pg-columns",
            setting("provider", "搜索服务商"),
            setting("credential_secret_id", "凭据引用 ID"),
          ),
          hint("只填写 Secret 引用 ID，请勿输入明文密钥。"),
          box(
            "pg-divider",
            el("h3", null, "域名范围"),
            hint("多个域名用英文逗号分隔。"),
          ),
          box(
            "pg-columns",
            setting("allowed_domains", "允许访问", true),
            setting("blocked_domains", "禁止访问", true),
          ),
          task("保存联网工具配置", async () => {
            await send("/web-tools", draft, "PUT");
            message("设置已保存");
          }),
        );
      } else if (activeTab === "workflows") {
        card.append(hint("插件接入和版本发布由企业工作流统一管理。"),el("a",{href:"#company/workflows"},"配置企业工作流"));
      }
    } catch (e) {
      card.append(el("p", { role: "alert" }, e.message));
    }
  }
  const lifetime = new AbortController();
  window.addEventListener(
    "keydown",
    (e) => {
      if (
        e.key === "Escape" &&
        !e.defaultPrevented &&
        !dialog.open &&
        !document.querySelector(
          '[role="dialog"],[role="alertdialog"],[role="listbox"]',
        )
      )
        closePane();
    },
    { signal: lifetime.signal },
  );
  root.append(
    el("style", null, styles),
    el(
      "header",
      { className: "pg-page-header" },
      box(
        "praxis-title",
        el("h1", null, employee ? "我的插件" : t.title),
        el(
          "praxis-tip",
          employee
            ? {
                label: "我的插件",
                text: "查看已授权插件，安装到个人容器。同一容器中的工作区共享安装结果。",
              }
            : { label: t.title, text: t.desc },
        ),
      ),
      row(
        command(
          "refresh",
          "刷新",
          async (event) => {
            const btn = event.currentTarget;
            btn.disabled = true;
            message("");
            try {
              await refresh();
            } finally {
              btn.disabled = false;
            }
          },
          "pg-refresh",
        ),
        !employee && command("settings", "管理设置", () => settings()),
      ),
    ),
    notice,
    tabs,
    content,
    box("pg-modal-host", dialog),
  );
  container.replaceChildren(root);
  if (employee) void loadEmployee();
  else switchTab("list");
  return {
    unmount() {
      disposed = true;
      closePane();
      lifetime.abort();
      dialog.close();
      container.replaceChildren();
    },
  };
}
window.__PRAXIS_CONSOLE_SOURCE_MODULE_REGISTRY_V1__?.register({
  moduleKey: AUDIENCE,
  ownerService: AUDIENCE,
  version: "0.3.4",
  exports: { mountPraxisPluginsModule, mountEmployeePlugins },
});
