// Petit JavaScript du site : 4 choses seulement
// 1. le bouton de thème clair/sombre
// 2. les suggestions pendant qu'on tape dans la recherche
// 3. le bouton "version chromatique" sur la fiche
// 4. les animations des combats

// ----- 1. Thème -----
var boutonTheme = document.getElementById("theme");
if (boutonTheme) {
    boutonTheme.addEventListener("click", function () {
        var actuel = document.documentElement.dataset.theme;
        if (!actuel) {
            // pas encore choisi : on regarde le thème du système
            actuel = window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
        }
        var nouveau = actuel === "dark" ? "light" : "dark";
        document.documentElement.dataset.theme = nouveau;
        try { localStorage.setItem("theme", nouveau); } catch (e) {}
    });
}

// ----- 2. Suggestions -----
function activerSuggestions(champ) {
    var liste = document.createElement("ul");
    liste.className = "suggestions";
    liste.hidden = true;
    champ.parentNode.appendChild(liste);

    var minuteur = null;
    var choix = -1; // la suggestion choisie avec les flèches

    function cacher() {
        liste.hidden = true;
        choix = -1;
    }

    function afficher(resultats) {
        liste.innerHTML = "";
        if (resultats.length === 0) { cacher(); return; }
        resultats.forEach(function (p) {
            var li = document.createElement("li");
            var a = document.createElement("a");
            a.href = "/pokemon/" + p.id;

            var img = document.createElement("img");
            img.src = p.image;
            img.alt = "";
            var nom = document.createElement("span");
            nom.textContent = p.nom;
            var petit = document.createElement("small");
            petit.textContent = "#" + String(p.id).padStart(3, "0");

            a.appendChild(img);
            a.appendChild(nom);
            a.appendChild(petit);
            li.appendChild(a);
            liste.appendChild(li);
        });
        liste.hidden = false;
        choix = -1;
    }

    function chercher() {
        var texte = champ.value.trim();
        if (texte === "") { cacher(); return; }
        fetch("/api/suggestions?q=" + encodeURIComponent(texte))
            .then(function (reponse) { return reponse.json(); })
            .then(function (donnees) {
                if (Array.isArray(donnees)) { afficher(donnees); }
            })
            .catch(function () { cacher(); });
    }

    // on attend 200 ms après la dernière touche (pour ne pas surcharger le serveur)
    champ.addEventListener("input", function () {
        clearTimeout(minuteur);
        minuteur = setTimeout(chercher, 200);
    });

    // flèches haut/bas, Entrée et Échap
    champ.addEventListener("keydown", function (e) {
        var liens = liste.querySelectorAll("a");
        if (liste.hidden || liens.length === 0) { return; }

        if (e.key === "ArrowDown" || e.key === "ArrowUp") {
            e.preventDefault();
            if (choix >= 0) { liens[choix].classList.remove("actif"); }
            if (e.key === "ArrowDown") { choix = (choix + 1) % liens.length; }
            else { choix = (choix - 1 + liens.length) % liens.length; }
            liens[choix].classList.add("actif");
        } else if (e.key === "Enter" && choix >= 0) {
            e.preventDefault();
            window.location = liens[choix].href;
        } else if (e.key === "Escape") {
            cacher();
        }
    });

    // on cache la liste quand on clique ailleurs
    document.addEventListener("click", function (e) {
        if (e.target !== champ && !liste.contains(e.target)) { cacher(); }
    });
}

document.querySelectorAll("input[data-suggest]").forEach(activerSuggestions);

// ----- 3. Version chromatique -----
var bouton = document.getElementById("bouton-shiny");
var image = document.getElementById("image-pokemon");
if (bouton && image) {
    var chromatique = false;
    bouton.addEventListener("click", function () {
        chromatique = !chromatique;
        image.src = chromatique ? image.dataset.shiny : image.dataset.normal;
        bouton.textContent = chromatique ? "Voir la version normale" : "✨ Voir la version chromatique";
    });
}

// ----- 4. Combats -----
// Sans JavaScript, le combat marche quand même (la page se recharge).
// Avec : on joue le tour sans recharger, et on montre chaque action une par une.
var tourEnCours = false;

function attendre(ms) {
    return new Promise(function (suite) { setTimeout(suite, ms); });
}

// montre une action : le texte, l'animation et la barre de PV
function montrer(evenement) {
    var texte = document.getElementById("dernier-tour");
    var ligne = document.createElement("li");
    ligne.textContent = evenement.textContent;
    texte.replaceChildren(ligne);

    var d = evenement.dataset;
    var sprite = document.getElementById("sprite-" + d.camp);
    if (!sprite || !d.effet) { return; }

    // la fiche avec les PV : l'adversaire est en premier dans la page
    var fiche = document.querySelectorAll(".fiche-combat")[d.camp === "1" ? 0 : 1];
    if (d.effet === "change") {
        sprite.classList.remove("effet-ko");
        sprite.querySelector("img").src = d.image;
        fiche.querySelector(".nom-combat").textContent = d.nom;
    }
    fiche.querySelector(".pv").textContent = d.pv;
    fiche.querySelector(".pvmax").textContent = d.pvmax;
    var barre = fiche.querySelector(".remplie");
    barre.style.width = d.pourcent + "%";
    var couleur = d.pourcent <= 20 ? "faible" : (d.pourcent <= 50 ? "moyen" : "bon");
    barre.className = "remplie niveau-" + couleur;

    sprite.classList.remove("effet-attaque", "effet-coup", "effet-soin", "effet-change");
    void sprite.offsetWidth; // oblige le navigateur à relancer l'animation
    sprite.classList.add("effet-" + d.effet);
}

async function jouerTour(formulaire) {
    tourEnCours = true;
    var donnees = new URLSearchParams(new FormData(formulaire));
    document.querySelectorAll("#combat button").forEach(function (b) { b.disabled = true; });

    try {
        var reponse = await fetch(formulaire.action, { method: "POST", body: donnees });
        var html = await reponse.text();
        var page = new DOMParser().parseFromString(html, "text/html");
        var nouveau = page.getElementById("combat");
        if (!nouveau) { window.location = reponse.url; return; }

        var evenements = nouveau.querySelectorAll("#dernier-tour li");
        for (var i = 0; i < evenements.length; i++) {
            montrer(evenements[i]);
            await attendre(evenements[i].dataset.effet === "attaque" ? 700 : 1000);
        }
        document.getElementById("combat").replaceWith(nouveau);
        // on remet le clavier au bon endroit
        var premier = nouveau.querySelector(".commandes button:not(:disabled), .fin-combat button");
        if (premier) { premier.focus({ preventScroll: true }); }
    } catch (e) {
        window.location = "/combat/jeu"; // en cas de problème, on recharge
    }
    tourEnCours = false;
}

document.addEventListener("submit", function (e) {
    if (!e.target.matches("form[data-tour]")) { return; }
    e.preventDefault();
    if (!tourEnCours) { jouerTour(e.target); }
});
