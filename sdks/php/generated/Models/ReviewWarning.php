<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * One thing a review warns of (ADR 0272). A warning never blocks a schedule or a send.
*/
class ReviewWarning implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ReviewWarning and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ReviewWarning
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ReviewWarning {
        return new ReviewWarning();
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
     * Gets the code property value. What the warning is
     * @return ReviewWarningCode|null
    */
    public function getCode(): ?ReviewWarningCode {
        $val = $this->getBackingStore()->get('code');
        if (is_null($val) || $val instanceof ReviewWarningCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'code'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'code' => fn(ParseNode $n) => $o->setCode($n->getEnumValue(ReviewWarningCode::class)),
            'figures' => fn(ParseNode $n) => $o->setFigures($n->getObjectValue([ReviewWarningFigures::class, 'createFromDiscriminatorValue'])),
            'finding' => fn(ParseNode $n) => $o->setFinding($n->getObjectValue([LintFinding::class, 'createFromDiscriminatorValue'])),
            'message' => fn(ParseNode $n) => $o->setMessage($n->getStringValue()),
        ];
    }

    /**
     * Gets the figures property value. The figures behind the warning
     * @return ReviewWarningFigures|null
    */
    public function getFigures(): ?ReviewWarningFigures {
        $val = $this->getBackingStore()->get('figures');
        if (is_null($val) || $val instanceof ReviewWarningFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'figures'");
    }

    /**
     * Gets the finding property value. The lint finding behind a `content` warning
     * @return LintFinding|null
    */
    public function getFinding(): ?LintFinding {
        $val = $this->getBackingStore()->get('finding');
        if (is_null($val) || $val instanceof LintFinding) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'finding'");
    }

    /**
     * Gets the message property value. What to know, in the server's words
     * @return string|null
    */
    public function getMessage(): ?string {
        $val = $this->getBackingStore()->get('message');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'message'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('code', $this->getCode());
        $writer->writeObjectValue('figures', $this->getFigures());
        $writer->writeObjectValue('finding', $this->getFinding());
        $writer->writeStringValue('message', $this->getMessage());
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
     * Sets the code property value. What the warning is
     * @param ReviewWarningCode|null $value Value to set for the code property.
    */
    public function setCode(?ReviewWarningCode $value): void {
        $this->getBackingStore()->set('code', $value);
    }

    /**
     * Sets the figures property value. The figures behind the warning
     * @param ReviewWarningFigures|null $value Value to set for the figures property.
    */
    public function setFigures(?ReviewWarningFigures $value): void {
        $this->getBackingStore()->set('figures', $value);
    }

    /**
     * Sets the finding property value. The lint finding behind a `content` warning
     * @param LintFinding|null $value Value to set for the finding property.
    */
    public function setFinding(?LintFinding $value): void {
        $this->getBackingStore()->set('finding', $value);
    }

    /**
     * Sets the message property value. What to know, in the server's words
     * @param string|null $value Value to set for the message property.
    */
    public function setMessage(?string $value): void {
        $this->getBackingStore()->set('message', $value);
    }

}
