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
 * The email's document and style described to an agent (ADR 0218): what it writes as `doc` and`style`
*/
class EmailSchemaResult implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EmailSchemaResult and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EmailSchemaResult
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EmailSchemaResult {
        return new EmailSchemaResult();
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
     * Gets the document property value. The JSON Schema (draft 2020-12) of the document: BlockNote's `Block[]` restricted to theEmail blocks, their props, inline content and styles
     * @return JsonObject|null
    */
    public function getDocument(): ?JsonObject {
        $val = $this->getBackingStore()->get('document');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'document'");
    }

    /**
     * Gets the example property value. A valid document to start from
     * @return array<EmailBlock>|null
    */
    public function getExample(): ?array {
        $val = $this->getBackingStore()->get('example');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EmailBlock::class);
            /** @var array<EmailBlock>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'example'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'document' => fn(ParseNode $n) => $o->setDocument($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'example' => fn(ParseNode $n) => $o->setExample($n->getCollectionOfObjectValues([EmailBlock::class, 'createFromDiscriminatorValue'])),
            'rules' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setRules($val);
            },
            'style' => fn(ParseNode $n) => $o->setStyle($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the rules property value. What the schemas leave to words: their custom formats (`link-url`, `image-url`,`variable-name`) and the limits of a document
     * @return array<string>|null
    */
    public function getRules(): ?array {
        $val = $this->getBackingStore()->get('rules');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'rules'");
    }

    /**
     * Gets the style property value. The JSON Schema (draft 2020-12) of the message's style
     * @return JsonObject|null
    */
    public function getStyle(): ?JsonObject {
        $val = $this->getBackingStore()->get('style');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'style'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('document', $this->getDocument());
        $writer->writeCollectionOfObjectValues('example', $this->getExample());
        $writer->writeCollectionOfPrimitiveValues('rules', $this->getRules());
        $writer->writeObjectValue('style', $this->getStyle());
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
     * Sets the document property value. The JSON Schema (draft 2020-12) of the document: BlockNote's `Block[]` restricted to theEmail blocks, their props, inline content and styles
     * @param JsonObject|null $value Value to set for the document property.
    */
    public function setDocument(?JsonObject $value): void {
        $this->getBackingStore()->set('document', $value);
    }

    /**
     * Sets the example property value. A valid document to start from
     * @param array<EmailBlock>|null $value Value to set for the example property.
    */
    public function setExample(?array $value): void {
        $this->getBackingStore()->set('example', $value);
    }

    /**
     * Sets the rules property value. What the schemas leave to words: their custom formats (`link-url`, `image-url`,`variable-name`) and the limits of a document
     * @param array<string>|null $value Value to set for the rules property.
    */
    public function setRules(?array $value): void {
        $this->getBackingStore()->set('rules', $value);
    }

    /**
     * Sets the style property value. The JSON Schema (draft 2020-12) of the message's style
     * @param JsonObject|null $value Value to set for the style property.
    */
    public function setStyle(?JsonObject $value): void {
        $this->getBackingStore()->set('style', $value);
    }

}
