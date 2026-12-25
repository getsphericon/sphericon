<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A Step that POSTs a JSON body to a hook URL, as a request writes it. A secret omitted or blank keeps the stored value of the Step with the same id; a URL with another scheme, host or port asks for the header values and the signing secret again.
*/
class HttpStepInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new HttpStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return HttpStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): HttpStepInput {
        return new HttpStepInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the body property value. The Liquid JSON request body: strings JSON-escaped, up to 64 KiB, must render to valid JSON, also with every tag empty
     * @return string|null
    */
    public function getBody(): ?string {
        $val = $this->getBackingStore()->get('body');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'body'");
    }

    /**
     * Gets the clearSecret property value. Remove the signing secret on save
     * @return bool|null
    */
    public function getClearSecret(): ?bool {
        $val = $this->getBackingStore()->get('clearSecret');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clearSecret'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'body' => fn(ParseNode $n) => $o->setBody($n->getStringValue()),
            'clearSecret' => fn(ParseNode $n) => $o->setClearSecret($n->getBooleanValue()),
            'headers' => fn(ParseNode $n) => $o->setHeaders($n->getCollectionOfObjectValues([AutomationHttpHeaderInput::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'secret' => fn(ParseNode $n) => $o->setSecret($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(HttpStepInput_type::class)),
            'url' => fn(ParseNode $n) => $o->setUrl($n->getStringValue()),
        ];
    }

    /**
     * Gets the headers property value. Up to 5 request headers
     * @return array<AutomationHttpHeaderInput>|null
    */
    public function getHeaders(): ?array {
        $val = $this->getBackingStore()->get('headers');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationHttpHeaderInput::class);
            /** @var array<AutomationHttpHeaderInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'headers'");
    }

    /**
     * Gets the id property value. The Step's id; omitted, the Step is given one. Send the id it was read with so the Step keeps its secrets.
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the name property value. The Step's name, fixed when it is created: later Steps read the response it kept as`http.<name>` (ADR 0161). A save that renames the Step, or gives it a name another HTTP stepor Wait for event of the Automation holds, in any version, is refused, naming the Step.
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the secret property value. Signing secret, a Standard Webhooks key (base64, optionally prefixed `whsec_`): when set, the request is signed with Standard Webhooks. Omitted or blank, an edited Step keeps the stored secret.
     * @return string|null
    */
    public function getSecret(): ?string {
        $val = $this->getBackingStore()->get('secret');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secret'");
    }

    /**
     * Gets the type property value. The type property
     * @return HttpStepInput_type|null
    */
    public function getType(): ?HttpStepInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof HttpStepInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the url property value. Hook URL to POST to, trimmed. Omitted or blank, an edited Step keeps the stored URL. Up to 2 KiB, http or https.
     * @return string|null
    */
    public function getUrl(): ?string {
        $val = $this->getBackingStore()->get('url');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'url'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('body', $this->getBody());
        $writer->writeBooleanValue('clearSecret', $this->getClearSecret());
        $writer->writeCollectionOfObjectValues('headers', $this->getHeaders());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeStringValue('secret', $this->getSecret());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeStringValue('url', $this->getUrl());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the body property value. The Liquid JSON request body: strings JSON-escaped, up to 64 KiB, must render to valid JSON, also with every tag empty
     * @param string|null $value Value to set for the body property.
    */
    public function setBody(?string $value): void {
        $this->getBackingStore()->set('body', $value);
    }

    /**
     * Sets the clearSecret property value. Remove the signing secret on save
     * @param bool|null $value Value to set for the clearSecret property.
    */
    public function setClearSecret(?bool $value): void {
        $this->getBackingStore()->set('clearSecret', $value);
    }

    /**
     * Sets the headers property value. Up to 5 request headers
     * @param array<AutomationHttpHeaderInput>|null $value Value to set for the headers property.
    */
    public function setHeaders(?array $value): void {
        $this->getBackingStore()->set('headers', $value);
    }

    /**
     * Sets the id property value. The Step's id; omitted, the Step is given one. Send the id it was read with so the Step keeps its secrets.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the name property value. The Step's name, fixed when it is created: later Steps read the response it kept as`http.<name>` (ADR 0161). A save that renames the Step, or gives it a name another HTTP stepor Wait for event of the Automation holds, in any version, is refused, naming the Step.
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the secret property value. Signing secret, a Standard Webhooks key (base64, optionally prefixed `whsec_`): when set, the request is signed with Standard Webhooks. Omitted or blank, an edited Step keeps the stored secret.
     * @param string|null $value Value to set for the secret property.
    */
    public function setSecret(?string $value): void {
        $this->getBackingStore()->set('secret', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param HttpStepInput_type|null $value Value to set for the type property.
    */
    public function setType(?HttpStepInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the url property value. Hook URL to POST to, trimmed. Omitted or blank, an edited Step keeps the stored URL. Up to 2 KiB, http or https.
     * @param string|null $value Value to set for the url property.
    */
    public function setUrl(?string $value): void {
        $this->getBackingStore()->set('url', $value);
    }

}
