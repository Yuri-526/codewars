<h1>Compare within margin</h1>

<a href="https://www.codewars.com/kata/56453a12fcee9a6c4700009c/train/go">Check this kata here</a>
<p>Create a function close_compare that accepts 3 parameters: a, b, and an optional margin. 
The function should return whether a is lower than, close to, or higher than b. </p>

<p>Please note the following:</p>

<ul>
<li>When a is close to b, return 0.</li>
<li>For this challenge, a is considered "close to" b if margin is greater than or equal to the absolute distance between a and b.</li>
</ul>

<p>Otherwise...</p>

<ul>
<li>When a is less than b, return -1.</li>
<li>When a is greater than b, return 1.</li>
</ul>

<p>If margin is not given, treat it as if it were zero.</p>

<p>Assume: margin >= 0.</p>

<p>Tip: Some languages have a way to make parameters optional.</p>


<b>Example 1</b>

<p>If a = 3, b = 5, and margin = 3, then close_compare(a, b, margin) should return 0.</p>

<p>This is because a and b are no more than 3 numbers apart.</p>


<b>Example 2</b>

<p>If a = 3, b = 5, and margin = 0, then close_compare(a, b, margin) should
return -1.</p>

<p>This is because the distance between a and b is greater than 0, and a is
less than b.</p>
