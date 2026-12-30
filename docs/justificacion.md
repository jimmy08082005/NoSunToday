# Gestor de Dependencias

Teniendo en cuenta estos aspectos, en primer lugar se ha decidido buscar el estándar de Go para gestionar las dependencias. Indagando en la documentación oficial de Go, el estándar utilizado para gestionar las dependencias es Go Modules, que viene integrado junto a la instalación de Go (https://go.dev/doc/modules/managing-dependencies). Se ha buscado a su vez información sobre otros gestores de dependencias que no sean el estándar, sin embargo todos están obsoletos y recomiendan utilizar Go Modules. Teniendo en cuenta esto, se ha tomado la decisión de utilizar el gestor de dependencias integrado para que todo fluya de la mejor manera.

# Gestor de Tareas

La decisión sobre el gestor de tareas depende de los siguientes criterios:

- Tiempo de instalación.
- Tiempo de ejecución.

- make: permite automatizar comandos repetitivos. Su instalación en muchos entornos no es necesaria (viene instalado por defecto). Es la más simple de configurar aunque su sintaxis en ocasiones puede resultar algo liosa. Buscando acerca de este gestor de tareas, encontré un post en Reddit dónde cataloga este gestor como uno de los mejores para este tipo de tareas (https://www.reddit.com/r/golang/comments/5f0st7/preferred_task_manager_for_go_projects/). Se ha hecho una medición del tiempo de instalación en un docker con la imagen de Ubuntu, que no viene por defecto instalado, dando el siguiente resultado:
![Captura de la medición de make](../IMAGENES/justi5.png)
Otro criterio importante a la hora de decantarse por un gestor de tareas u otro es el tiempo de ejecución de las tareas. En el caso de make, la orden check tarda lo siguiente:
![Captura del tiempo de ejecución de make](../IMAGENES/justi8.png)

- Task: es una herramienta que la propia documentación de Go trata como un gestor de tareas con el objetivo de ser más simple y sencillo de usar que make (https://pkg.go.dev/github.com/go-task/task). El mayor inconveniente con respecto a make es el proceso de instalación, que es algo más complejo:
![Captura de la medición de Task](../IMAGENES/justi6.png)
El binario ocupa 74 MB (mucho más que make) y hay que utilizar estos comandos para añadir /go/bin al PATH:
echo 'export PATH=$PATH:$HOME/go/bin' >> ~/.bashrc
source ~/.bashrc
En cuanto al tiempo de ejecución, Task tarda lo siguiente:
![Captura de la medición de Task](../IMAGENES/justi10.png)

- Just: gestor de tareas estándar de Rust. Al igual que Task, tiene una sintaxis más clara que make, sin embargo, es un binario externo escrito con Rust, por lo que los entornos o colaboradores del proyecto lo tienen que instalar por separado.
![Captura de la medición de Just](../IMAGENES/justi7.png)
El tiempo de instalación también es algo más elevado que make y Task.
En cuanto al tiempo de ejecución, Just tarda lo siguiente:
![Captura del tiempo de ejecución de Just](../IMAGENES/justi9.png)

- tj/robo: este gestor de tareas tiene una sintaxis nativa en YAML y está diseñado exclusivamente a tareas. El problema principal es que su mantenimiento es escaso a día de hoy. La instalación tampoco viene integrada como make.
![Captura de la medición de tj/robo](../IMAGENES/justi11.png)
En cuanto al tiempo de ejecución, tj/robo tarda lo siguiente:
![Captura del tiempo de ejecución de tj/robo](../IMAGENES/justi12.png)

Aunque todas las opciones son aceptables, siendo todas estables y mantenidas, el hecho de tener que depender de binarios externos tanto para Task como para Just, hace que me decante por utilizar make, pese a tener una sintaxis algo más quisquillosa. Además, teniendo en cuenta el importante criterio sobre el tiempo de ejecución, task tarda bastante más que make y just, cuyos ambos gestores de tareas tienen tiempos similares, ligeramente inferiores en make, por lo que otra razón para decidirse por este simple y efectivo gestor. Se descarta tj/robo pues es un proyecto algo antiguo.

# Herramientas para Tests

## Biblioteca de Aserciones

Para elegir la biblioteca de aserciones, se siguen los siguientes criterios:


- Tiempo de Ejecución

Opciones:

- "Simular" aserciones. Testing, el framework nativo que usa Go para escribir los tests, no dispone como tal de una biblioteca de aserciones, aunque es posible hacer las comparacions de forma manual, es decir, la aserción sería un if que compara y llama a "t.Errorf" si no se cumple. Para calcular el tiempo de ejecución, se realiza con la herramienta "Hyperfine" que permite medir la orden completa desde el sistema operativo. Además todas las mediciones se hacen con el comando "go test -count=1 ./..." para forzar que en cada iteración se ejecuten realmente los tests. Además "Hyperfine" permite hacer pruebas de calentamiento para estabilizar cachés de disco del SO. Se realizan 20 iteraciones sobre el test "ruta_optima_test.go" que solo utiliza testing.
![Captura del tiempo de ejecución de testing](../IMAGENES/justi13.png)
Usando testing para comprobar manualmente podemos observar que el tiempo real de ejecución tras 20 mediciones es de 147.8 ms de media.

- testify. Funciona tanto como para escribir los tests como para usarse como biblioteca de aserciones. Se instala con "go get" y esta compuesta de varios paquetes, siendo "assert" el paquete que incluye las aserciones. Para medir el tiempo de ejecución, se vuelve a utilizar el comando anterior pero realizando modificaciones en el test medido para que haga uso de la biblioteca de aserciones de testify.
![Extracto código usando testify](../IMAGENES/justi14.png)
Aquí se puede ver un extracto del test reescrito usando testify. Ahora, en cuanto al tiempo de ejecución:
![Captura del tiempo de ejecución de testify](../IMAGENES/justi15.png)
Usando testify como biblioteca de aserciones podemos observar que el tiempo real de ejecución tras 20 mediciones es de 240.3 ms de media.

- Gomega. Gomega es una Biblioteca de "matchers" que viene emparejada con Ginkgo (Test Runner) dónde las aserciones se pueden leer como frases (Expect(x).To(Matcher)). Nuevamente se utiliza "Hyperfine" para las mediciones de tiempo, no sin antes reescribir el código haciendo uso de esta biblioteca de aserciones:
![Extracto código usando Gomega](../IMAGENES/justi16.png)
Aquí se puede ver un extracto del test reescrito usando Gomega. Ahora, en cuanto al tiempo de ejecución:
![Captura del tiempo de ejecución de Gomega](../IMAGENES/justi17.png)
Usando Gomega como biblioteca de aserciones podemos observar que el tiempo real de ejecución tras 20 mediciones es de 254.6 ms de media.

La decisión final es utilizar testing directamente para escribir las comparaciones. El criterio avala mi decisión, pues tiene el menor tiempo de ejecución de media entre las tres opciones.

## Framework

Para elegir el Framework, se siguen los siguientes criterios:


- Tiempo de Ejecución

Opciones:

- Testing. Framework nativo y estándar de Go. Se usa el comando "go test" para ejecutar los ficheros con "_test.go" que incorporan los tests sobre un paquete en específico. Para comprobar el tiempo de ejecución se va a utilizar "Hyperfine" con la herramienta de CLI "go test", la propia herramienta de Testing. Las mediciones se hacen sobre el test "ruta_optima_test.go". El tiempo de ejecución va a ser el mismo que se midió para decidir la biblioteca de aserciones, 146.0 ms - 147.8 ms de media.

- Ginkgo. Es un framework BDD (desarrollo guiado por comportamiento) completo. Tiene su propia herramienta CLI, por lo que usaremos esta herramienta para comparar. Se ha reescrito el test para que haga uso de este Framework, además del fichero "pueblo_suite_test.go" que se necesita para ejecutar el código.
![Extracto código usando Ginkgo](../IMAGENES/justi21.png)
Aquí se observa un extracto del código, utilizando describe. En cuanto al tiempo de ejecución:
![Captura del tiempo de instalación de Ginkgo](../IMAGENES/justi20.png)
El tiempo de ejecución de media usando Ginkgo es de 492.8 ms

- franela/goblin. Framework minimalista, inspirado en Mocha, que añade sobre Testing. Se reescribe el test usando franela/goblin (no requiere ningún archivo adicional):
![Extracto código usando franela/goblin](../IMAGENES/justi23.png)
Aquí se observa un extracto del código, que también usa describe. En cuanto al tiempo de ejecución:
![Captura del tiempo de instalación de franela/goblin](../IMAGENES/justi24.png)
El tiempo de ejecución de media usando franela/goblin es de 149.5 ms

Se decide finalmente utilizar testing como el Framework. El tiempo de ejecución de Ginkgo es bastante superior al de testing y el de franela/goblin, aunque ligeramente, también es superior.

## Herramientas CLI

Para elegir la herramienta para ejecutar los tests, se siguen los siguientes criterios:


- Tiempo de Ejecución

Opciones:

- "Go test". El estándar de Go, viene al instalar el lenguaje. Es compatible con los frameworks que se han barajado como candidatos.

- "Ginkgo -v". El CLI de Ginkgo. Es legible y la información se entiende adecuadamente.


Para comprobar y medir el criterio definido, se utiliza "Hyperfine" para calcular el tiempo de ejecución de media tras 20 iteraciones, todas sobre el mismo test "ruta_optima_test.go". Como Ginkgo necesita ciertas modificaciones para ejecutar la herramienta, primero se analizan "go test":
![Captura del tiempo de ejecución de "Go test"](../IMAGENES/justi18.png)
El tiempo de ejecución de media usando "go test" es de 146.0 ms (como pasaba al medir testing en la biblioteca de aserciones). 

Falta analizar Ginkgo. Se utiliza el mismo código que para el framework:
![Código del archivo "pueblo_suite_test.go"](../IMAGENES/justi19.png)
Ahora Gingko podrá ejecutar el mismo test que las otras herramientas, por lo que procedemos a calcular el tiempo de ejecución:
![Captura del tiempo de ejecución de Ginkgo](../IMAGENES/justi20.png)
El tiempo de ejecución de media usando Ginkgo es de 492.8 ms, el mismo que para el framework.

Se decide finalmente utilizar "go test", el cúal además es compatible con todos los frameworks que se van a ver a continuación. Ginko tarda bastante más, por lo que lo descartamos.

## Contenedores

Para la imagen que voy a usar en mi proyecto, voy a seguir los siguientes criterios de búsqueda:

- Imagenes oficiales o verificadas. 
- Imagenes que traigan el lenguaje instalado (Go) en su última versión
- Imagenes estables y mantenidas

Para buscar la imagen que pasará los tests, miro en Docker Hub las diferentes imagenes. Introduzco en el buscador el término "go" y filtro por "Docker Official Image", pues son las imágenes oficiales. Golang es la única que trae Go y su compilador instalado, por lo que descarto las otras. También existen diversas variantes de Golang, vamos a considerar una basada en Alpine, otra basada en Debian y una de desarrollo (-tip). También, buscando imágenes con el filtro "Verified Publisher", he encontrado las siguientes con Go instalado en su última versión:

- cimg/go

Estas son las que contenían tags con la última versión.

Por último existen imagenes open source, que aplicando el filtro se ha encontrado la siguiente candidata:

- openeuler/go

Después de seguir estos criterios de búsqueda, otra opción plausible es utilizar imagenes de sistemas operativos como debian (y su versión slim), alpine o ubuntu, aunque en estos habría que instalar la versión del lenguaje.

Una vez determinados los candidatos, los criterios de elección son los siguientes:

- Minimas herramientas posibles para la ejecución de los tests. En mi caso, no utilizo bibliotecas externas como herramientas de tests, por lo que con instalar Go basta. Lo único que habría que tener disponible es el task runner, que en mi caso es Make.
- Tiempo que tarda la imagen en instalarse en GitHub Actions y en pasar los tests allí.
- Tamaño de la imagen.

Se crea por tanto un Dockerfile para cada una de las candidatas y se comprueba que pasen los tests:

- Golang (debian): 
![Captura de Golang debian](../IMAGENES/justi25.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño Golang debian](../IMAGENES/justi26.png)
Esta imagen trae más herramientas de las necesarias (como gcc).

- Golang (Alpine):
![Captura de Golang Alpine](../IMAGENES/justi27.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño Golang Alpine](../IMAGENES/justi28.png)
Esta herramienta no trae Make, hay que instalarlo aparte.

- Golang (-tip Alpine):
![Captura de Golang Alpine -tip](../IMAGENES/justi41.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño Golang Alpine -tip](../IMAGENES/justi40.png)

- cimg/go:
![Captura de cimg/go](../IMAGENES/justi29.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño cimg/go](../IMAGENES/justi30.png)

- openeuler/go:
![Captura de openeuler/go](../IMAGENES/justi42.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño openeuler/go](../IMAGENES/justi43.png)

Ahora vamos con las imagenes base a las que añadimos Go y Make.

- Ubuntu:
![Captura de ubuntu](../IMAGENES/justi31.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño ubuntu](../IMAGENES/justi32.png)

- Debian:
![Captura de debian](../IMAGENES/justi33.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño debian](../IMAGENES/justi34.png)

- Debian (slim):
![Captura de debian slim](../IMAGENES/justis1.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño debian slim](../IMAGENES/justis2.png)

- Alpine:
![Captura de Alpine](../IMAGENES/justi35.png)
En cuanto al tamaño de la imagen:
![Captura de tamaño Alpine](../IMAGENES/justi36.png)

Comparando los tamaños de las imagenes en local (tanto Disk Usage como Content Size), tanto la imagen de Golang Alpine como la base de Alpine son las que menor tamaño tienen, sin embargo las diferencias entre ellas son muy pequeñas para decantarse por una u otra, por lo que se mide a continuación el tamaño en Docker Hub y el tiempo de instalación y ejecución de tests en GitHub Actions:

![Captura de tamaños de DockerHub](../IMAGENES/justi37.png)

![Captura de tiempos en GitHub Actions](../IMAGENES/justi38.png)

![Captura de tamaños de DockerHub nuevos](../IMAGENES/justi44.png)

![Captura de tiempos en GitHub Actions nuevos](../IMAGENES/justi45.png)

![Captura de tamaños de DockerHub debian slim](../IMAGENES/justis3.png)

![Captura de tiempos en GitHub Actions debian slim](../IMAGENES/justis4.png)

Nuevamente se observa como los tamaños de la imagen base de Alpine y Golang Alpine son los más bajos, pero es en Golang Alpine dónde el tiempo de instalación y ejecución de tests es más bajo (17.1 s frente a 20.08 s de la imagen base de Alpine), por lo que finalmente me decantó por utilizar Golang Alpine.

## Sistemas de Integración Continua

Primero comenzamos buscando candidatos para el sistema de integración continua encargado de ejecutar los tests cuando haya modificaciones en el código. Para ello, se establecen los siguientes criterios de búsqueda:

- Sistema que ofrezca un servicio totalmente gratuito o al menos "Freemium"

- Sistema que contenga un DSL para la configuración de la Infraestructura Virtual

- Sistema que se pueda conectar a GitHub (se activa automáticamente al hacer push en mi repositorio)

Se han encontrado los siguientes candidatos que cumplen con estos criterios de búsqueda:

- GitHub Actions: se menciona en el guión como posible candidato. Es nativo de Github y claramente compatible con Checks API

- CircleCI: también mencionado en el guión. Se integra bien con Github y es compatible con Checks API

- Semaphore CI: el otro que destaca en el guión. Cumple como los otros candidatos

- Harness: tiene plan gratuito, su DSL es YAML, se puede conectar a Github y es compatible con Checks API

- AppVeyor: plan gratuito, YAML como DSL y es compatible tanto con Github como con Checks API

Después de determinar los candidatos, se establecen los criterios de selección. Nos vamos a quedar con los tres mejores sistemas para cada una de las tres versiones de go en las que vamos a ejecutar los tests (una estable, una de desarrollo y la estable más reciente, pues go no tiene versiones LTS, en este caso la 1.26 al ser la versión anterior que aún conserva soporte oficial):

- Tiempo de ejecución de Tests

- Tiempo del setup (todo lo que no sea la ejecución de los tests)

Definidos los criterios de selección, probamos en cada uno de los sistemas para cada una de las tres versiones:

- Github Actions:
 - Versión estable (del contenedor):

    ![Captura de tiempos de versión estable](../IMAGENES/justi46.png)

    El tiempo de ejecución de tests es 11 s y de setup 8 s

 - Versión de desarrollo:
    
    ![Captura de tiempos de versión desarrollo](../IMAGENES/justi47.png)

    El tiempo de ejecución de tests es 10 s y de setup 17 s
 
 - Versión mínima: 

    ![Captura de tiempos de versión mínima](../IMAGENES/justi48.png)

    El tiempo de ejecución de tests es 9 s y de setup 2 s

- CircleCI:
 - Versión estable (del contenedor):

    ![Captura de tiempos de versión estable](../IMAGENES/justi49.png)

    El tiempo de ejecución de tests es 9 s y de setup 6 s

 - Versión de desarrollo:
    
    ![Captura de tiempos de versión desarrollo](../IMAGENES/justi50.png)

    El tiempo de ejecución de tests es 8 s y de setup 12 s
 
 - Versión mínima: 

    ![Captura de tiempos de versión mínima](../IMAGENES/justi51.png)

    El tiempo de ejecución de tests es 12 s y de setup 7 s

- Semaphore CI:
 - Versión estable (del contenedor):

    ![Captura de tiempos de versión estable](../IMAGENES/justi52.png)

    El tiempo de ejecución de tests es 7 s y de setup 12 s

 - Versión de desarrollo:
    
    ![Captura de tiempos de versión desarrollo](../IMAGENES/justi53.png)

    El tiempo de ejecución de tests es 8 s y de setup 15 s
 
 - Versión mínima: 

    ![Captura de tiempos de versión mínima](../IMAGENES/justi54.png)

    El tiempo de ejecución de tests es 6 s y de setup 14 s

- Harness:
 - Versión estable (del contenedor):

    ![Captura de tiempos de versión estable](../IMAGENES/justi55.png)

    El tiempo de ejecución de tests es 8 s y de setup 46 s

 - Versión de desarrollo:
    
    ![Captura de tiempos de versión desarrollo](../IMAGENES/justi56.png)

    El tiempo de ejecución de tests es 8 s y de setup 41 s
 
 - Versión mínima: 

    ![Captura de tiempos de versión mínima](../IMAGENES/justi57.png)

    El tiempo de ejecución de tests es 10 s y de setup 49 s

- AppVeyor:
 - Versión estable (del contenedor):

    ![Captura de tiempos de versión estable](../IMAGENES/justi58.png)

    El tiempo de ejecución de tests es 33 s y de setup 21 s

 - Versión de desarrollo:
    
    ![Captura de tiempos de versión desarrollo](../IMAGENES/justi59.png)

    El tiempo de ejecución de tests es 40 s y de setup 42 s
 
 - Versión mínima: 

    ![Captura de tiempos de versión mínima](../IMAGENES/justi60.png)

    El tiempo de ejecución de tests es 30 s y de setup 35 s


Ahora que ya se han analizado todos los sistemas, según los tiempos medidos se decide finalmente por utilizar Circle CI para testear la versión estable de mi contenedor (1.27) pues tiene los tiempos más bajos en su totalidad. Para la versión de desarrollo se va a utilizar Semaphore pues es la que tiene tiempos más abajos (sin contar Circle CI puesto que ya la vamos a usar para la versión estable) y por último para la versión antigua más estable (fijada en go.mod, la versión 1.26) se va a utilizar Github Actions, al tener también tiempos más bajos con respecto a Harness y AppVeyor.

## Registros de Actividad (logs)

Para encontrar las posibles candidatas para utilizar como servicio de logging en mi proyecto, he seguido los siguientes criterios de búsqueda:

- Que esté mantenida.

- Que sea compatible con la versión del lenguaje de proyecto.

Aplicando esos filtros, he encontrado las siguientes candidatas:

- log/slog. 

- zerolog.

- zap.

Para decidir cúal utilizar finalmente en mi proyecto, he seguido el siguiente criterio:

- Que no requiera dependencias externas.

Y la única librería de esas tres que no es externa es la estándar de Go, log/slog. Depender de librerías externas añade carga para un proyecto que no necesita el extra de rendimiento que tanto zerolog como zap ofrecen.

## Librerías de Configuración

Buscando información sobre las diferentes librerías de configuración de Go se han encontrado las siguientes candidatas:

- os.LookupEnv + flag

- koanf

- viper

- caarlos0

Los criterios que voy a seguir para decidir que librería usar son los siguientes:

- Soporte con configuración remota (etcd)

- Capaz de leer ficheros .env

- Dependencias

Teniendo en cuenta estos criterios, tanto os.LookupEnv + flag como caarlos0 no leen ficheros .env, por lo que la decisión es si utilizar koanf o viper. Ambas tienen soporte con proveedores como etcd por lo que el criterio de desempate son las dependencias, puesto que con koanf solo importas lo que usas mientras que viper arrastra bastantes dependencias. Por lo tanto, me decanto por koanf en este caso.

  








