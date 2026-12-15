### rei - an untyped lambda calculus interpreter

#### examples

```
> (\x.x)
λx.x

> identity = (\x.x)
λx.x

> identity (\y.y)
λy.y

> constant = (\x.\y.x)
λx.λy.x

> constant a b
a

> compose = (\f.\g.\x.f (g x))
λf.λg.λx.f (g x)

> compose (\x.x) (\y.y)
λx.λy.y

> true = (\t.\f.t)
λt.λf.t

> false = (\t.\f.f)
λt.λf.f

> true a b
a

> false a b
b

> succ = (\n.\f.\x.f (n f x))
λn.λf.λx.f (n f x)

> succ (\f.\x.f x)
λf.λx.f (f x)
```

#### references

- [a tutorial introduction to lambda calculus](https://arxiv.org/pdf/1503.09060)
