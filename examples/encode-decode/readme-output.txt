encoder.AddQuad(rdf.Quad{Triple:rdf.Triple{Subject:"http://example.com/s", Predicate:"http://example.com/p", Object:rdf.BlankNode{Identifier:rdf.bnDefault{v:1}}}, GraphName:"http://example.com/"})

JELLY (base64)
SwoOCgwQAkigH1CWAVggeAIKF1IVEhNodHRwOi8vZXhhbXBsZS5jb20vCgVKAxIBcwoFSgMSAXAKAkoACg4aDAoCCAEqAFICYjBqAA==

DECODED (nquads)
<http://example.com/s> <http://example.com/p> _:b0 <http://example.com/> .
