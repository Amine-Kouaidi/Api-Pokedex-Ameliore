# Pokédex en Go

Un site web fait en Go (bibliothèque standard uniquement, aucun package externe) qui affiche tous les Pokémon en français. Les données viennent de l'API gratuite [Tyradex](https://tyradex.app).

## Ce que le site permet de faire

**Recherche**
- Recherche par nom français ou anglais, par numéro (`25` ou `#25`), par catégorie ("Souris") ou par talent. Les accents et les majuscules sont ignorés (`electrik` trouve `Électrik`).
- Les résultats sont classés par pertinence (nom exact, début du nom, puis le reste).
- Suggestions pendant qu'on tape (avec les flèches du clavier).
- Filtres : type, 2e type, génération, **classe** (Normal, Légendaire, Fabuleux, Ultra-Chimère, Paradoxe), **stade d'évolution** (Sans évolution, Basique, Stade 1, Stade 2), talent, groupe d'œuf, stats minimum (PV, attaque, défense, att. spé., déf. spé., vitesse, total).
- Tri par numéro, nom, chaque stat, total, taille ou poids, dans les deux sens.
- Pagination (24 Pokémon par page) qui garde les filtres.

**Fiche d'un Pokémon**
- Image normale et version chromatique, types, classe, stade, génération, catégorie.
- Les 6 stats avec barres de couleur et total.
- Taille, poids, taux de capture, XP au niveau 100, groupes d'œuf, ratio mâle/femelle, talents (avec les talents cachés).
- **Chaîne d'évolution** complète avec les conditions (niveau, pierre, bonheur…) et les méga-évolutions.
- Faiblesses et résistances groupées (×4, ×2, ×½, ×¼, ×0).
- Boutons Précédent / Suivant, Ajouter à l'équipe, Comparer.

**Combats** (`/combat`)
- Duel 1 contre 1 (adversaire choisi ou au hasard, de force proche) ou combat avec toute son équipe.
- 3 niveaux de difficulté, 4 attaques par Pokémon, faiblesses, coups critiques, brûlure, poison, paralysie, potions et changement de Pokémon.
- Palmarès (victoires, défaites, meilleure série) gardé dans un cookie, et bouton Revanche.
- Animations en JavaScript, mais le combat marche aussi sans JavaScript.

**Quiz** (`/quiz`)
- Deviner un Pokémon avec sa silhouette, par génération, avec le score.

**Autres pages**
- `/comparer` : deux Pokémon face à face, stat par stat, et une estimation du gagnant (200 combats simulés).
- `/equipe` : équipe de 6 Pokémon (gardée dans un cookie) avec stats moyennes et tableau des faiblesses communes.
- `/classements` : le top 10 de chaque stat, des plus grands et des plus lourds.
- `/stats` : combien de Pokémon par type, génération, classe et stade.
- `/hasard` : un Pokémon au hasard. L'accueil montre le Pokémon du jour.
- Thème clair / sombre (bouton ◐ en haut), site adapté au téléphone.
- Vraies pages d'erreur : 400, 404, 503 (API en panne), 504 (API trop lente).

**API JSON** (pour réutiliser les données)
- `GET /api/pokemon` : mêmes filtres que la recherche (`?type=Feu&tri=attaque&ordre=desc&page=2`)
- `GET /api/pokemon/25` : un Pokémon
- `GET /api/suggestions?q=pika` : autocomplétion

## Lancement

1. Ouvrir un terminal dans le dossier du projet
2. Lancer le serveur : `go run .`
3. Ouvrir le navigateur : http://localhost:8080

Pour arrêter le serveur : `Ctrl + c`.

Au premier lancement, la liste complète est téléchargée (ça peut prendre quelques secondes), puis gardée en mémoire 1 heure et dans le fichier `data/pokemon.json`. Si l'API est en panne, le site continue de marcher grâce à ce fichier. Quand la liste est trop vieille, le site la donne quand même tout de suite et la met à jour en arrière-plan.

Options (facultatives) :
- `PORT=9000 go run .` change le port
- `API_URL=http://... go run .` change l'adresse de l'API

## Tests

```
go test ./...
```

## Structure du projet

```
main.go            démarre le serveur
api/               les appels HTTP vers Tyradex
models/            les structs (Pokemon, Filtre...) + la classe et le stade
services/          la logique : cache, recherche, fiche, comparaison, équipe, classements, combats, quiz
controllers/       reçoivent les requêtes et choisissent la page
routes/            la liste des adresses du site
helpers/           affichage des templates, fonctions de texte
templates/         les pages HTML
assets/            CSS et JavaScript
data/              cache de la liste (créé automatiquement)
```

## À savoir

- L'API Tyradex ne donne pas les attaques. Elles sont écrites dans `models/attaques.go` : 2 par type, avec des puissances simplifiées par rapport aux vrais jeux. Un Pokémon a 4 attaques qui dépendent de ses types.
- Les combats sont gardés en mémoire pendant 2 heures : si on redémarre le serveur, ils sont perdus (le palmarès reste).
- L'API Tyradex ne donne pas la classe (légendaire, fabuleux…). Elle est calculée avec des listes de numéros écrites dans `models/classes.go` (jusqu'à la génération 9). Pour un nouveau Pokémon, il suffit d'ajouter son numéro dans la bonne liste.
- Le stade d'évolution est calculé à partir de la chaîne d'évolution donnée par l'API.
