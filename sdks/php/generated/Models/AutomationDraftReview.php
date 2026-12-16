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
 * What a person approves when they publish an automation (ADR 0132): who wrote its draft since it was last published, and the hosts it reaches. It warns and never blocks.
*/
class AutomationDraftReview implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationDraftReview and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationDraftReview
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationDraftReview {
        return new AutomationDraftReview();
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
     * Gets the authors property value. Every author of a change to the automation's draft since it was last published, earliest first; none when it has no draft
     * @return array<Author>|null
    */
    public function getAuthors(): ?array {
        $val = $this->getBackingStore()->get('authors');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, Author::class);
            /** @var array<Author>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'authors'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'authors' => fn(ParseNode $n) => $o->setAuthors($n->getCollectionOfObjectValues([Author::class, 'createFromDiscriminatorValue'])),
            'hosts' => fn(ParseNode $n) => $o->setHosts($n->getCollectionOfObjectValues([ReviewHost::class, 'createFromDiscriminatorValue'])),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'structuralWarnings' => fn(ParseNode $n) => $o->setStructuralWarnings($n->getCollectionOfObjectValues([AutomationStructuralWarning::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the hosts property value. Every host the links and images of the draft's messages reach (the live version's when it has no draft), and the host of every HTTP step URL the draft adds against the live version, each once and by name, then the links whose host is decided per recipient. An HTTP step shows only its host, never its URL
     * @return array<ReviewHost>|null
    */
    public function getHosts(): ?array {
        $val = $this->getBackingStore()->get('hosts');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ReviewHost::class);
            /** @var array<ReviewHost>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hosts'");
    }

    /**
     * Gets the revision property value. The automation's revision the review was computed on (ADR 0119): Publish names the revision it approves
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the structuralWarnings property value. Structural warnings of the definition this review would publish. A warning alone never blocks Publish.
     * @return array<AutomationStructuralWarning>|null
    */
    public function getStructuralWarnings(): ?array {
        $val = $this->getBackingStore()->get('structuralWarnings');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationStructuralWarning::class);
            /** @var array<AutomationStructuralWarning>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'structuralWarnings'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('authors', $this->getAuthors());
        $writer->writeCollectionOfObjectValues('hosts', $this->getHosts());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeCollectionOfObjectValues('structuralWarnings', $this->getStructuralWarnings());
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
     * Sets the authors property value. Every author of a change to the automation's draft since it was last published, earliest first; none when it has no draft
     * @param array<Author>|null $value Value to set for the authors property.
    */
    public function setAuthors(?array $value): void {
        $this->getBackingStore()->set('authors', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the hosts property value. Every host the links and images of the draft's messages reach (the live version's when it has no draft), and the host of every HTTP step URL the draft adds against the live version, each once and by name, then the links whose host is decided per recipient. An HTTP step shows only its host, never its URL
     * @param array<ReviewHost>|null $value Value to set for the hosts property.
    */
    public function setHosts(?array $value): void {
        $this->getBackingStore()->set('hosts', $value);
    }

    /**
     * Sets the revision property value. The automation's revision the review was computed on (ADR 0119): Publish names the revision it approves
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the structuralWarnings property value. Structural warnings of the definition this review would publish. A warning alone never blocks Publish.
     * @param array<AutomationStructuralWarning>|null $value Value to set for the structuralWarnings property.
    */
    public function setStructuralWarnings(?array $value): void {
        $this->getBackingStore()->set('structuralWarnings', $value);
    }

}
