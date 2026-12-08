---
title: "P-value vs Effect Size"
date: "2024-01-17"
description: "Interpreting significant results when n gets large"
tags: ["technical", "python", "data", "code", "stats"]
category: "technical"
draft: true
---

## Overview

Usually data sets with massive sample sizes are a good thing. Well I would say it's always a good thing provided you can hold it in memory. But sometimes large datasets can throw a wrench in your hypothesis testing.

If a stakeholder comes to me and wants to know if two samples are statistically different and their dataset has 500k observations, I know that whatever test I used would give me a significant result, telling me in essence that the samples were different. Well, that's true, but how "different" are they? If I just give them a p-value of 3x10<sup>-20</sup> and say, "yea they're different" that doesn't really help much (even if that is what they asked).

## The Test
Let's say this dataset is drawn from the same underlying distribution. I can test that with the **Two-Sample Kolmogorov-Smirnov (KS) Test**. This is a non-parametric test that looks at the cumulative distributions of the two samples.

The test statistic is the **D-Statistic**, or the maximum absolute difference between the two CDFs.

The **p-value** answers the following question: What is the probability of observing a D-statistic as large or larger than the one I observed given the two samples are derived from the same distribution?

```python
x = np.random.normal(loc=0, scale=1, size=20)
y = np.random.normal(loc=0, scale=1.2, size=20)
z = np.random.normal(loc=0.2, scale=1, size=20)
```
![normal distributions](/media/legacy/normal_distributions.png)

The KS test will compare the CDFs to one another, and find the maximum absolute difference. Which is indicated by the blue dotted line.

![normal cdfs](/media/legacy/normal_cdfs.png)

Now if you're not familiar with empirical cumulative distribution plots, don't worry they aren't too common. The y-axis is interpreted as "the probability of observing a value equal to or less than x P(X < x)" and the x-axis is your variable of interest.

<hr>

## Decreasing P-value
As our sample size increases, the power of our statistical test increases, resulting in smaller differences being detected and smaller p-values being calculated.

```python
# repeat for sample sizes 10 -> 1000
sample_sizes = range(10, 1000)

data = {n: [] for n in sample_sizes}

for n in sample_sizes:

    # data
    y = np.random.normal(loc=0, scale=1.2, size=n)
    z = np.random.normal(loc=0.2, scale=1, size=n)
```

![p values](/media/legacy/p_values.png)

While I may anticipate this outcome, *it will come as a shock (either good or bad) to the non-technical stakeholder waiting for my results*. Now to be clear, the p-values to the right of the figure are not "incorrect" or "false positives". As we can see in the code snippet, the data are indeed not the same, therefore as the sample size increases our test can pick up on these differences. That's why it is important to look at sample size to put the results into perspective.

<hr>

## Effect Size
Unlike the p-value, our effect size does not increase or decrease linearly, but plateaus around n=200 and actually become less variable as we approach sample sizes of n=1000

![d stat](/media/legacy/d_stat.png)

If we plot the rolling medians of both the p-value and D statistic, we can see more clearly how the relationship between the two.

![rolling median](/media/legacy/rolling_median.png)

## Wrapping up
For a lot of people, a p-value is sort of a yes or no metric. It's different or not different. My intervention worked or it didn't work. While a significant result in most classic studies is important because sample sizes are not infinite, it's important to consider effect size to put significant results into perspective.

<hr>

If you feel like this helped you out, feel free to click the link below and support this post. Here's my cat Vader for encouragement.

![vader](/media/legacy/vader.jpg)

