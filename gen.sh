#!/bin/bash
> species.txt
echo "[]string{" >> species.txt
MAX=$(curl -sq https://swapi.dev/api/species/ | jq '.count')
i=1
while [[ $i -le $MAX ]]; do
    name=$(curl -sq https://swapi.dev/api/species/$i/ | jq -r '.name')
    language=$(curl -sq https://swapi.dev/api/species/$i/ | jq -r '.language')
    homeworldurl=$(curl -sq https://swapi.dev/api/species/$i/ | jq -r '.homeworld')
    if [[ $homeworldurl != "null" ]]; then
    homeworld=$(curl -sq $homeworldurl | jq -r '.name')
    fi
    if [[ $name == "Droid" ]]; then
        echo "\"Droid have no language and no homeworld\"," >> species.txt
    elif [[ $name == "Yoda's species" ]]; then
        echo "\"Yoda's species and homeworld are unknown\"," >> species.txt
    else
        echo "\"$name species speaks $language language and live on $homeworld\"," >> species.txt
    fi
    ((i = i + 1))
done
echo "}" >> species.txt