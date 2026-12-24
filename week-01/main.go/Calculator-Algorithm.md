// Algorithm for Simple Calculator
1. Display welcome message and supported operators
2. LOOP:
   a. Prompt user for first number (A)
      - Validate: must be a number; re-prompt on invalid input
      - Allow "quit" to exit at any time
   b. Prompt user for operator (+, -, *, /)
      - Validate: must be one of the four symbols
   c. Prompt user for second number (B)
      - Validate: must be a number
   d. IF operator == "/" AND B == 0:
         Display "division by zero" error
      ELSE:
         Compute result using the chosen operator
         Display the equation (e.g. 5 + 3 = 8)
   e. Ask "Calculate again?"
      - If yes: repeat from step 2
      - If no:  print "Goodbye!" and exit
	  