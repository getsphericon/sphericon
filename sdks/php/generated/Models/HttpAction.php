<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * An Action that POSTs a JSON body to a URL (ADR 0039). Its URL, header values and signing secretare secrets: never read back.
*/
class HttpAction implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new HttpAction and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return HttpAction
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): HttpAction {
        return new HttpAction();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the body property value. Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'body' => fn(ParseNode $n) => $o->setBody($n->getStringValue()),
            'hasSecret' => fn(ParseNode $n) => $o->setHasSecret($n->getBooleanValue()),
            'headers' => fn(ParseNode $n) => $o->setHeaders($n->getCollectionOfObjectValues([AutomationHttpHeader::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(HttpAction_type::class)),
        ];
    }

    /**
     * Gets the hasSecret property value. Whether a signing secret is stored
     * @return bool|null
    */
    public function getHasSecret(): ?bool {
        $val = $this->getBackingStore()->get('hasSecret');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hasSecret'");
    }

    /**
     * Gets the headers property value. The request headers, only the names are returned
     * @return array<AutomationHttpHeader>|null
    */
    public function getHeaders(): ?array {
        $val = $this->getBackingStore()->get('headers');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationHttpHeader::class);
            /** @var array<AutomationHttpHeader>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'headers'");
    }

    /**
     * Gets the id property value. Action id. Send it back on edit so the Action keeps its secrets.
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
     * Gets the type property value. The type property
     * @return HttpAction_type|null
    */
    public function getType(): ?HttpAction_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof HttpAction_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('body', $this->getBody());
        $writer->writeBooleanValue('hasSecret', $this->getHasSecret());
        $writer->writeCollectionOfObjectValues('headers', $this->getHeaders());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the body property value. Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped
     * @param string|null $value Value to set for the body property.
    */
    public function setBody(?string $value): void {
        $this->getBackingStore()->set('body', $value);
    }

    /**
     * Sets the hasSecret property value. Whether a signing secret is stored
     * @param bool|null $value Value to set for the hasSecret property.
    */
    public function setHasSecret(?bool $value): void {
        $this->getBackingStore()->set('hasSecret', $value);
    }

    /**
     * Sets the headers property value. The request headers, only the names are returned
     * @param array<AutomationHttpHeader>|null $value Value to set for the headers property.
    */
    public function setHeaders(?array $value): void {
        $this->getBackingStore()->set('headers', $value);
    }

    /**
     * Sets the id property value. Action id. Send it back on edit so the Action keeps its secrets.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param HttpAction_type|null $value Value to set for the type property.
    */
    public function setType(?HttpAction_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
