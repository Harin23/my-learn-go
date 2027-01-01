# Module 1 answers

Two to four sentences each, in your own words. You're graded on the reasoning, not the grammar.

**1. Why does this print 2 and not 2.5, and what's the smallest fix?** `fmt.Println(float64(5 / 2))`

Your answer: convert before division. `fmt.Println(float64(5) / float64(2))`

**2. In JS, a variable you never set is `undefined`. What does Go do instead? Name one bug this prevents and one new bug it could cause.**

Your answer: It sets the value to the type's zero value. Prevents NaNs and other bugs where dev may forget to initialize the value first. Introduces bugs where the defaulting to zero value results in unintentional 0 value initialization. 

**3. Go refuses to compile if you leave an unused variable or import. Do you think that's a good trade? Why?**

Your answer: That's a good trade because it prevents deadcode. Which happens a lot in js.
